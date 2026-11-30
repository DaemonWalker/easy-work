//go:build windows

package main

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestConvertMeetingMediaTo16kMonoWAV(t *testing.T) {
	const frames = 48000
	data := make([]byte, frames*4)
	for i := 0; i < frames; i++ {
		binary.LittleEndian.PutUint16(data[i*4:], uint16(int16(12000)))
		binary.LittleEndian.PutUint16(data[i*4+2:], uint16(int16(8000)))
	}
	header := make([]byte, 44)
	copy(header, "RIFF")
	binary.LittleEndian.PutUint32(header[4:], uint32(36+len(data)))
	copy(header[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(header[16:], 16)
	binary.LittleEndian.PutUint16(header[20:], 1)
	binary.LittleEndian.PutUint16(header[22:], 2)
	binary.LittleEndian.PutUint32(header[24:], 48000)
	binary.LittleEndian.PutUint32(header[28:], 48000*4)
	binary.LittleEndian.PutUint16(header[32:], 4)
	binary.LittleEndian.PutUint16(header[34:], 16)
	copy(header[36:], "data")
	binary.LittleEndian.PutUint32(header[40:], uint32(len(data)))
	source := filepath.Join(t.TempDir(), "stereo.wav")
	if err := os.WriteFile(source, append(header, data...), 0644); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "recording.wav")
	if err := convertMeetingMedia(context.Background(), source, destination); err != nil {
		t.Fatal(err)
	}
	samples, err := readWAV(destination)
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) < audioSampleRate-2 || len(samples) > audioSampleRate+2 {
		t.Fatalf("重采样后的时长错误: %d samples", len(samples))
	}
	for i := 100; i < len(samples)-100; i++ {
		if samples[i] < 9900 || samples[i] > 10100 {
			t.Fatalf("混音后的 PCM 样本错误: index=%d value=%d", i, samples[i])
		}
	}
	info, err := audioRecordingInfo(destination)
	if err != nil || info.DurationMS < 999 || info.DurationMS > 1001 {
		t.Fatalf("转换后的录音元数据错误: %+v %v", info, err)
	}
}
