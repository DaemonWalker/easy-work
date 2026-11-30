//go:build !windows

package main

import (
	"context"
	"errors"
)

func convertMeetingMedia(context.Context, string, string) error {
	return errors.New("会议媒体解码仅支持 Windows")
}
