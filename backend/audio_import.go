package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
)

const maxMeetingUploadBytes int64 = 4 << 30

var errMeetingUploadTooLarge = errors.New("会议文件不能超过 4 GB")

type mediaDecoder func(context.Context, string, string) error

func meetingChinesePrompt(source string) string {
	return "【待翻译文本】\n" + source + "\n\n【翻译任务】\n将以上会议原文完整翻译为自然、准确的简体中文。保留说话内容、语气、条件、否定、逻辑关系、数字、代码和专有名词，不摘要、不补充、不解释；已经是中文的内容保持原意并整理为通顺中文。只输出译文。"
}

func validMeetingUpload(name string) (string, bool) {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".mp4", ".m4a", ".mp3", ".wav":
		return ext, true
	default:
		return "", false
	}
}

func (m *AudioManager) Import(parts *multipart.Reader, body io.ReadCloser) (state AudioSessionState, err error) {
	m.mu.RLock()
	closed := m.closed
	m.mu.RUnlock()
	if closed {
		return AudioSessionState{}, errors.New("音频服务正在退出")
	}
	taskID, taskCtx, err := m.tasks.Start(context.Background(), "audio_upload")
	if err != nil {
		return AudioSessionState{}, err
	}
	readDone := make(chan struct{})
	go func() {
		select {
		case <-taskCtx.Done():
			_ = body.Close()
		case <-readDone:
		}
	}()
	defer close(readDone)
	handedOff := false
	meetingID := id()
	workDir := filepath.Join(m.store.dir, "audio", meetingID)
	defer func() {
		if !handedOff {
			m.tasks.Finish(taskID)
			_ = os.RemoveAll(workDir)
		}
	}()
	m.tasks.Stage(taskID, "接收会议文件")
	var filename, sourcePath, whisperModel, chatModel string
	for {
		part, nextErr := parts.NextPart()
		if errors.Is(nextErr, io.EOF) {
			break
		}
		if nextErr != nil {
			if taskCtx.Err() != nil {
				return AudioSessionState{}, errors.New(taskError(taskCtx.Err()))
			}
			return AudioSessionState{}, nextErr
		}
		switch part.FormName() {
		case "whisper_model", "chat_model":
			value, readErr := io.ReadAll(io.LimitReader(part, 4097))
			if readErr != nil || len(value) > 4096 {
				return AudioSessionState{}, errors.New("会议模型参数无效")
			}
			if part.FormName() == "whisper_model" {
				whisperModel = string(value)
			} else {
				chatModel = string(value)
			}
		case "file":
			if sourcePath != "" || part.FileName() == "" {
				return AudioSessionState{}, errors.New("请只上传一个会议视频或音频文件")
			}
			filename = filepath.Base(part.FileName())
			ext, valid := validMeetingUpload(filename)
			if !valid {
				return AudioSessionState{}, errors.New("仅支持 MP4、M4A、MP3 或 WAV 会议文件")
			}
			if err = os.MkdirAll(workDir, 0755); err != nil {
				return AudioSessionState{}, err
			}
			sourcePath = filepath.Join(workDir, "source"+ext)
			file, createErr := os.OpenFile(sourcePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
			if createErr != nil {
				return AudioSessionState{}, createErr
			}
			written, copyErr := io.Copy(file, io.LimitReader(part, maxMeetingUploadBytes+1))
			closeErr := file.Close()
			if copyErr != nil {
				if taskCtx.Err() != nil {
					return AudioSessionState{}, errors.New(taskError(taskCtx.Err()))
				}
				return AudioSessionState{}, copyErr
			}
			if closeErr != nil {
				return AudioSessionState{}, closeErr
			}
			if written > maxMeetingUploadBytes {
				return AudioSessionState{}, errMeetingUploadTooLarge
			}
			if written == 0 {
				return AudioSessionState{}, errors.New("会议文件不能为空")
			}
		}
	}
	if sourcePath == "" {
		return AudioSessionState{}, errors.New("请选择要上传的会议视频或音频")
	}
	if whisperModel == "" {
		whisperModel = m.store.Settings().AudioTranscriptionModel
	}
	if chatModel == "" {
		chatModel = m.store.Settings().AudioTranscriptionChatModel
	}
	available := false
	for _, model := range m.whisper.Models() {
		available = available || model.ID == whisperModel
	}
	if !available {
		return AudioSessionState{}, errors.New("请选择可用的会后转录 Whisper 模型")
	}
	if _, ok := m.models.models[chatModel]; !ok || !isAudioTranslationModel(chatModel) {
		return AudioSessionState{}, errors.New("请选择可用的日译中 Chat 模型")
	}
	if err = taskCtx.Err(); err != nil {
		return AudioSessionState{}, errors.New(taskError(err))
	}
	m.tasks.Stage(taskID, "提取会议音频")
	log.Printf("会议文件上传完成: session=%s filename=%s", meetingID, filename)
	if err = m.decodeMedia(taskCtx, sourcePath, audioRecordingPath(m.store.dir, meetingID)); err != nil {
		if taskCtx.Err() != nil {
			return AudioSessionState{}, errors.New(taskError(taskCtx.Err()))
		}
		return AudioSessionState{}, fmt.Errorf("会议文件解码失败: %w", err)
	}
	_ = os.Remove(sourcePath)
	recording, err := audioRecordingInfo(audioRecordingPath(m.store.dir, meetingID))
	if err != nil {
		return AudioSessionState{}, err
	}
	if _, err = m.store.UpdateSettings(func(settings *Settings) error {
		settings.AudioTranscriptionModel = whisperModel
		settings.AudioTranscriptionChatModel = chatModel
		return nil
	}); err != nil {
		return AudioSessionState{}, errors.New("会议转录模型设置保存失败")
	}
	n := now()
	transcription := AudioTranscription{ID: id(), WhisperModel: whisperModel, ChatModel: chatModel, Status: "recognizing", Segments: []AudioSegment{}, CreatedAt: n, UpdatedAt: n}
	meeting := AudioMeeting{ID: meetingID, Source: "upload", Filename: filename, WhisperModel: whisperModel, ChatModel: chatModel, Segments: []AudioSegment{}, Recording: &recording, Transcriptions: []AudioTranscription{transcription}, CreatedAt: n, UpdatedAt: n}
	if err = m.store.AddAudioMeeting(meeting); err != nil {
		return AudioSessionState{}, errors.New("上传会议保存失败: " + err.Error())
	}
	ctx, cancel := context.WithCancel(taskCtx)
	session := &AudioSession{manager: m, meeting: meeting, ctx: ctx, cancel: cancel, taskID: taskID, processing: true, status: "transcribing", notify: make(chan struct{}, 1), subscribers: map[chan audioEvent]struct{}{}, runDone: make(chan struct{})}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		cancel()
		return AudioSessionState{}, errors.New("音频服务正在退出")
	}
	m.sessions[meetingID] = session
	m.wg.Add(1)
	m.mu.Unlock()
	handedOff = true
	go m.runUploadedTranscription(session, transcription.ID)
	log.Printf("会议文件转录开始: session=%s transcription=%s whisper=%s chat=%s", meetingID, transcription.ID, whisperModel, chatModel)
	return session.snapshot(), nil
}

func (m *AudioManager) runUploadedTranscription(session *AudioSession, transcriptionID string) {
	defer m.wg.Done()
	defer close(session.runDone)
	defer m.tasks.Finish(session.taskID)
	session.mu.RLock()
	ctx := session.ctx
	model := ""
	for _, transcription := range session.meeting.Transcriptions {
		if transcription.ID == transcriptionID {
			model = transcription.WhisperModel
			break
		}
	}
	session.mu.RUnlock()
	workDir := filepath.Join(m.store.dir, "audio", session.meeting.ID, "transcription-"+transcriptionID)
	if err := os.MkdirAll(workDir, 0755); err != nil {
		m.finishTranscription(session, transcriptionID, "failed", err)
		return
	}
	defer os.RemoveAll(workDir)
	count := 0
	err := forEachRecordedSegment(ctx, audioRecordingPath(m.store.dir, session.meeting.ID), func(segment capturedAudio) error {
		count++
		m.tasks.Stage(session.taskID, fmt.Sprintf("会议文件识别第 %d 段", count))
		return m.transcribeSegment(ctx, session, transcriptionID, model, workDir, segment)
	})
	if err == nil && count == 0 {
		err = errors.New("会议文件中未检测到可识别的语音")
	}
	if err == nil {
		session.mu.Lock()
		var saved AudioMeeting
		saved, err = m.store.UpdateAudioMeeting(session.meeting.ID, func(meeting *AudioMeeting) error {
			for i := range meeting.Transcriptions {
				if meeting.Transcriptions[i].ID == transcriptionID {
					meeting.Transcriptions[i].Translate = true
					meeting.Transcriptions[i].Status = "translating"
					meeting.Transcriptions[i].UpdatedAt = now()
					return nil
				}
			}
			return errors.New("会议文件转录版本不存在")
		})
		if err == nil {
			session.meeting = saved
		}
		session.mu.Unlock()
	}
	if err == nil {
		session.publishState()
		err = m.translateTranscription(ctx, session, transcriptionID)
	}
	if err != nil {
		if ctx.Err() != nil {
			m.finishTranscription(session, transcriptionID, "stopped", nil)
		} else {
			m.finishTranscription(session, transcriptionID, "failed", err)
		}
		return
	}
	m.finishTranscription(session, transcriptionID, "complete", nil)
}
