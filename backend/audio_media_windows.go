//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	mfSourceReaderFirstAudioStream = 0xfffffffd
	mfSourceReaderAllStreams       = 0xfffffffe
	mfSourceReaderFError           = 0x1
	mfSourceReaderFEndOfStream     = 0x2
)

var (
	mfMediaTypeAudio          = syscall.GUID{Data1: 0x73647561, Data3: 0x0010, Data4: [8]byte{0x80, 0x00, 0x00, 0xaa, 0x00, 0x38, 0x9b, 0x71}}
	mfAudioFormatPCM          = syscall.GUID{Data1: 0x00000001, Data3: 0x0010, Data4: [8]byte{0x80, 0x00, 0x00, 0xaa, 0x00, 0x38, 0x9b, 0x71}}
	mfMTMajorType             = syscall.GUID{Data1: 0x48eba18e, Data2: 0xf8c9, Data3: 0x4687, Data4: [8]byte{0xbf, 0x11, 0x0a, 0x74, 0xc9, 0xf9, 0x6a, 0x8f}}
	mfMTSubtype               = syscall.GUID{Data1: 0xf7e34c9a, Data2: 0x42e8, Data3: 0x4714, Data4: [8]byte{0xb7, 0x4b, 0xcb, 0x29, 0xd7, 0x2c, 0x35, 0xe5}}
	mfMTAudioNumChannels      = syscall.GUID{Data1: 0x37e48bf5, Data2: 0x645e, Data3: 0x4c5b, Data4: [8]byte{0x89, 0xde, 0xad, 0xa9, 0xe2, 0x9b, 0x69, 0x6a}}
	mfMTAudioSamplesPerSecond = syscall.GUID{Data1: 0x5faeeae7, Data2: 0x0290, Data3: 0x4c31, Data4: [8]byte{0x9e, 0x8a, 0xc5, 0x34, 0xf6, 0x8d, 0x9d, 0xba}}
	mfMTAudioBlockAlignment   = syscall.GUID{Data1: 0x322de230, Data2: 0x9eeb, Data3: 0x43bd, Data4: [8]byte{0xab, 0x7a, 0xff, 0x41, 0x22, 0x51, 0x54, 0x1d}}
	mfMTAudioBitsPerSample    = syscall.GUID{Data1: 0xf2deb57f, Data2: 0x40fa, Data3: 0x4764, Data4: [8]byte{0xaa, 0x33, 0xed, 0x4f, 0x2d, 0x1f, 0xf6, 0x69}}
)

type imfAttributesVtbl struct {
	iUnknownVtbl
	GetItem            uintptr
	GetItemType        uintptr
	CompareItem        uintptr
	Compare            uintptr
	GetUINT32          uintptr
	GetUINT64          uintptr
	GetDouble          uintptr
	GetGUID            uintptr
	GetStringLength    uintptr
	GetString          uintptr
	GetAllocatedString uintptr
	GetBlobSize        uintptr
	GetBlob            uintptr
	GetAllocatedBlob   uintptr
	GetUnknown         uintptr
	SetItem            uintptr
	DeleteItem         uintptr
	DeleteAllItems     uintptr
	SetUINT32          uintptr
	SetUINT64          uintptr
	SetDouble          uintptr
	SetGUID            uintptr
	SetString          uintptr
	SetBlob            uintptr
	SetUnknown         uintptr
	LockStore          uintptr
	UnlockStore        uintptr
	GetCount           uintptr
	GetItemByIndex     uintptr
	CopyAllItems       uintptr
}

type imfMediaTypeVtbl struct {
	imfAttributesVtbl
	GetMajorType       uintptr
	IsCompressedFormat uintptr
	IsEqual            uintptr
	GetRepresentation  uintptr
	FreeRepresentation uintptr
}

type imfMediaType struct{ Vtbl *imfMediaTypeVtbl }

type imfSourceReaderVtbl struct {
	iUnknownVtbl
	GetStreamSelection       uintptr
	SetStreamSelection       uintptr
	GetNativeMediaType       uintptr
	GetCurrentMediaType      uintptr
	SetCurrentMediaType      uintptr
	SetCurrentPosition       uintptr
	ReadSample               uintptr
	Flush                    uintptr
	GetServiceForStream      uintptr
	GetPresentationAttribute uintptr
}

type imfSourceReader struct{ Vtbl *imfSourceReaderVtbl }

type imfMediaBufferVtbl struct {
	iUnknownVtbl
	Lock             uintptr
	Unlock           uintptr
	GetCurrentLength uintptr
	SetCurrentLength uintptr
	GetMaxLength     uintptr
}

type imfMediaBuffer struct{ Vtbl *imfMediaBufferVtbl }

type imfSampleVtbl struct {
	imfAttributesVtbl
	GetSampleFlags            uintptr
	SetSampleFlags            uintptr
	GetSampleTime             uintptr
	SetSampleTime             uintptr
	GetSampleDuration         uintptr
	SetSampleDuration         uintptr
	GetBufferCount            uintptr
	GetBufferByIndex          uintptr
	ConvertToContiguousBuffer uintptr
}

type imfSample struct{ Vtbl *imfSampleVtbl }

func mediaFoundationResult(operation string, result uintptr) error {
	if int32(result) >= 0 {
		return nil
	}
	return fmt.Errorf("%s HRESULT 0x%08x", operation, uint32(result))
}

func convertMeetingMedia(ctx context.Context, sourcePath, destinationPath string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole32 := syscall.NewLazyDLL("ole32.dll")
	mfplat := syscall.NewLazyDLL("mfplat.dll")
	mfreadwrite := syscall.NewLazyDLL("mfreadwrite.dll")
	result, _, _ := ole32.NewProc("CoInitializeEx").Call(0, 0)
	if err := mediaFoundationResult("COM 初始化", result); err != nil {
		return err
	}
	defer ole32.NewProc("CoUninitialize").Call()
	result, _, _ = mfplat.NewProc("MFStartup").Call(0x00020070, 0)
	if err := mediaFoundationResult("Media Foundation 初始化", result); err != nil {
		return err
	}
	defer mfplat.NewProc("MFShutdown").Call()
	path, err := syscall.UTF16PtrFromString(sourcePath)
	if err != nil {
		return err
	}
	var reader *imfSourceReader
	result, _, _ = mfreadwrite.NewProc("MFCreateSourceReaderFromURL").Call(uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&reader)))
	if err = mediaFoundationResult("打开会议媒体", result); err != nil {
		return err
	}
	if reader == nil {
		return errors.New("Windows 未能创建会议媒体读取器")
	}
	defer releaseCOM((*iUnknown)(unsafe.Pointer(reader)))
	result, _, _ = syscall.SyscallN(reader.Vtbl.SetStreamSelection, uintptr(unsafe.Pointer(reader)), mfSourceReaderAllStreams, 0)
	if err = mediaFoundationResult("关闭视频流", result); err != nil {
		return err
	}
	result, _, _ = syscall.SyscallN(reader.Vtbl.SetStreamSelection, uintptr(unsafe.Pointer(reader)), mfSourceReaderFirstAudioStream, 1)
	if err = mediaFoundationResult("选择音轨", result); err != nil {
		return errors.New("会议文件没有可解码的音轨")
	}
	var outputType *imfMediaType
	result, _, _ = mfplat.NewProc("MFCreateMediaType").Call(uintptr(unsafe.Pointer(&outputType)))
	if err = mediaFoundationResult("创建输出音频格式", result); err != nil {
		return err
	}
	for _, key := range []*syscall.GUID{&mfMTMajorType, &mfMTSubtype} {
		value := &mfMediaTypeAudio
		if key == &mfMTSubtype {
			value = &mfAudioFormatPCM
		}
		result, _, _ = syscall.SyscallN(outputType.Vtbl.SetGUID, uintptr(unsafe.Pointer(outputType)), uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(value)))
		if err = mediaFoundationResult("配置 PCM 输出", result); err != nil {
			releaseCOM((*iUnknown)(unsafe.Pointer(outputType)))
			return err
		}
	}
	result, _, _ = syscall.SyscallN(reader.Vtbl.SetCurrentMediaType, uintptr(unsafe.Pointer(reader)), mfSourceReaderFirstAudioStream, 0, uintptr(unsafe.Pointer(outputType)))
	releaseCOM((*iUnknown)(unsafe.Pointer(outputType)))
	if err = mediaFoundationResult("设置 PCM 输出", result); err != nil {
		return err
	}
	var actualType *imfMediaType
	result, _, _ = syscall.SyscallN(reader.Vtbl.GetCurrentMediaType, uintptr(unsafe.Pointer(reader)), mfSourceReaderFirstAudioStream, uintptr(unsafe.Pointer(&actualType)))
	if err = mediaFoundationResult("读取 PCM 输出格式", result); err != nil {
		return err
	}
	values := make([]uint32, 4)
	for i, key := range []*syscall.GUID{&mfMTAudioNumChannels, &mfMTAudioSamplesPerSecond, &mfMTAudioBlockAlignment, &mfMTAudioBitsPerSample} {
		result, _, _ = syscall.SyscallN(actualType.Vtbl.GetUINT32, uintptr(unsafe.Pointer(actualType)), uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(&values[i])))
		if err = mediaFoundationResult("验证 PCM 输出格式", result); err != nil {
			releaseCOM((*iUnknown)(unsafe.Pointer(actualType)))
			return err
		}
	}
	releaseCOM((*iUnknown)(unsafe.Pointer(actualType)))
	format := waveFormat{FormatTag: 1, Channels: uint16(values[0]), SamplesPerSec: values[1], BlockAlign: uint16(values[2]), BitsPerSample: uint16(values[3])}
	if format.Channels == 0 || format.SamplesPerSec == 0 || format.BlockAlign == 0 || format.BitsPerSample != 16 {
		return errors.New("Windows 返回了不支持的 PCM 音频格式")
	}
	recorder, err := newAudioRecorder(destinationPath)
	if err != nil {
		return err
	}
	closed := false
	defer func() {
		if !closed {
			_ = recorder.file.Close()
		}
	}()
	pending := []byte{}
	converter := pcm16kMonoStream{format: format}
	for {
		if err = ctx.Err(); err != nil {
			return err
		}
		var actualStream, flags uint32
		var timestamp int64
		var sample *imfSample
		result, _, _ = syscall.SyscallN(reader.Vtbl.ReadSample, uintptr(unsafe.Pointer(reader)), mfSourceReaderFirstAudioStream, 0, uintptr(unsafe.Pointer(&actualStream)), uintptr(unsafe.Pointer(&flags)), uintptr(unsafe.Pointer(&timestamp)), uintptr(unsafe.Pointer(&sample)))
		if err = mediaFoundationResult("读取会议音频", result); err != nil {
			return err
		}
		if flags&mfSourceReaderFError != 0 {
			return errors.New("Windows 解码会议音轨时发生错误")
		}
		if sample != nil {
			var buffer *imfMediaBuffer
			result, _, _ = syscall.SyscallN(sample.Vtbl.ConvertToContiguousBuffer, uintptr(unsafe.Pointer(sample)), uintptr(unsafe.Pointer(&buffer)))
			releaseCOM((*iUnknown)(unsafe.Pointer(sample)))
			if err = mediaFoundationResult("读取音频采样缓冲", result); err != nil {
				return err
			}
			var data *byte
			var length uint32
			result, _, _ = syscall.SyscallN(buffer.Vtbl.Lock, uintptr(unsafe.Pointer(buffer)), uintptr(unsafe.Pointer(&data)), 0, uintptr(unsafe.Pointer(&length)))
			if err = mediaFoundationResult("锁定音频采样缓冲", result); err != nil {
				releaseCOM((*iUnknown)(unsafe.Pointer(buffer)))
				return err
			}
			if length > 0 {
				pending = append(pending, unsafe.Slice(data, length)...)
			}
			_, _, _ = syscall.SyscallN(buffer.Vtbl.Unlock, uintptr(unsafe.Pointer(buffer)))
			releaseCOM((*iUnknown)(unsafe.Pointer(buffer)))
			complete := len(pending) / int(format.BlockAlign) * int(format.BlockAlign)
			if complete > 0 {
				samples, convertErr := converter.Push(pending[:complete])
				if convertErr != nil {
					return convertErr
				}
				if err = recorder.Write(samples); err != nil {
					return err
				}
				pending = append(pending[:0], pending[complete:]...)
			}
		}
		if flags&mfSourceReaderFEndOfStream != 0 {
			break
		}
	}
	if len(pending) != 0 {
		return errors.New("解码后的 PCM 数据不完整")
	}
	if err = recorder.Write(converter.Flush()); err != nil {
		return err
	}
	if recorder.samples == 0 {
		return errors.New("会议音轨为空")
	}
	if err = recorder.Close(); err != nil {
		return err
	}
	closed = true
	return nil
}
