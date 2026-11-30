package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMeetingUploadTranscribesAndTranslates(t *testing.T) {
	chat := newMockLlama()
	startMock(t, "18181", chat, "chat")
	app := newTestApp(t)
	loaded(app, "chat", "Hy-MT2-7B-Q4_K_M.gguf")
	manager := NewAudioManager(app.store, app.models, app.tasks, audioTestWhisper(), nil)
	manager.decodeMedia = func(_ context.Context, sourcePath, destinationPath string) error {
		data, err := os.ReadFile(sourcePath)
		if err != nil || string(data) != "zoom media" {
			t.Fatalf("上传文件内容未完整接收: %q %v", data, err)
		}
		return writeWAV(destinationPath, speechChunk(4000))
	}
	app.audio = manager
	defer manager.Close()
	server := httptest.NewServer(app.routes())
	defer server.Close()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	_ = form.WriteField("whisper_model", "ggml-small.bin")
	_ = form.WriteField("chat_model", "Hy-MT2-7B-Q4_K_M.gguf")
	part, err := form.CreateFormFile("file", "zoom-meeting.mp4")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte("zoom media"))
	_ = form.Close()
	response, err := http.Post(server.URL+"/api/audio/uploads", form.FormDataContentType(), &body)
	if err != nil {
		t.Fatal(err)
	}
	var state AudioSessionState
	err = json.NewDecoder(response.Body).Decode(&state)
	response.Body.Close()
	if err != nil || response.StatusCode != 201 {
		t.Fatalf("会议上传失败: status=%d error=%v state=%+v", response.StatusCode, err, state)
	}
	if state.Meeting.Source != "upload" || state.Meeting.Filename != "zoom-meeting.mp4" || state.Meeting.Recording == nil || state.Meeting.Recording.Status != "ready" {
		t.Fatalf("上传会议元数据错误: %+v", state.Meeting)
	}
	manager.mu.RLock()
	session := manager.sessions[state.Meeting.ID]
	manager.mu.RUnlock()
	waitAudioRun(t, session)
	saved, ok := app.store.AudioMeeting(state.Meeting.ID)
	if !ok || len(saved.Transcriptions) != 1 {
		t.Fatalf("上传会议未保存转录版本: %+v", saved)
	}
	transcription := saved.Transcriptions[0]
	if transcription.Status != "complete" || !transcription.Translate || len(transcription.Segments) != 1 {
		t.Fatalf("上传会议转录未完成: %+v", transcription)
	}
	segment := transcription.Segments[0]
	if segment.Source != "原文1" || segment.Translation != "完成回复" || segment.Status != audioComplete {
		t.Fatalf("会议原文或中文译文错误: %+v", segment)
	}
	if chat.chatCalls.Load() != 1 {
		t.Fatalf("自动中文翻译调用次数错误: %d", chat.chatCalls.Load())
	}
	chat.mu.Lock()
	messages := chat.completion["messages"].([]any)
	prompt := messages[0].(map[string]any)["content"].(string)
	chat.mu.Unlock()
	if !strings.Contains(prompt, "将以上会议原文完整翻译") || strings.Contains(prompt, prompts[TabJa2zh]) {
		t.Fatalf("上传会议未使用通用中文翻译 Prompt: %q", prompt)
	}
	if _, err = os.Stat(filepath.Join(app.store.dir, "audio", saved.ID, "source.mp4")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("转换后的原始上传文件未清理: %v", err)
	}
	if _, _, err = app.tasks.Start(context.Background(), "chat"); err != nil {
		t.Fatalf("上传任务结束后全局互斥未释放: %v", err)
	} else {
		app.tasks.Finish(app.tasks.State().TaskID)
	}
}

func TestMeetingUploadRejectsUnsupportedFile(t *testing.T) {
	app := newTestApp(t)
	manager := NewAudioManager(app.store, app.models, app.tasks, audioTestWhisper(), nil)
	app.audio = manager
	defer manager.Close()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile("file", "notes.txt")
	_, _ = part.Write([]byte("not media"))
	_ = form.Close()
	req := httptest.NewRequest("POST", "/api/audio/uploads", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	rec := httptest.NewRecorder()
	app.routes().ServeHTTP(rec, req)
	if rec.Code != 400 || len(app.store.AudioMeetings()) != 0 || app.tasks.State().Busy {
		t.Fatalf("非法会议文件未被完整拒绝: status=%d meetings=%d task=%+v", rec.Code, len(app.store.AudioMeetings()), app.tasks.State())
	}
}

func TestMeetingUploadCancellationInterruptsBodyRead(t *testing.T) {
	app := newTestApp(t)
	manager := NewAudioManager(app.store, app.models, app.tasks, audioTestWhisper(), nil)
	defer manager.Close()
	reader, writer := io.Pipe()
	form := multipart.NewWriter(writer)
	go func() {
		_ = form.WriteField("whisper_model", "ggml-small.bin")
		_ = form.WriteField("chat_model", "Hy-MT2-7B-Q4_K_M.gguf")
		part, err := form.CreateFormFile("file", "meeting.mp4")
		if err == nil {
			_, _ = part.Write([]byte("partial upload"))
		}
	}()
	result := make(chan error, 1)
	go func() {
		_, err := manager.Import(multipart.NewReader(reader, form.Boundary()), reader)
		result <- err
	}()
	deadline := time.Now().Add(2 * time.Second)
	for !app.tasks.State().Busy && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !app.tasks.Stop() {
		t.Fatal("上传任务未进入可停止状态")
	}
	select {
	case err := <-result:
		if err == nil || !strings.Contains(err.Error(), "停止") {
			t.Fatalf("上传取消错误不明确: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("取消上传未中断文件读取")
	}
	_ = reader.Close()
	_ = writer.Close()
	if app.tasks.State().Busy || len(app.store.AudioMeetings()) != 0 {
		t.Fatalf("取消后残留任务或会议: task=%+v meetings=%d", app.tasks.State(), len(app.store.AudioMeetings()))
	}
}
