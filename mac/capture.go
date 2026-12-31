package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/hashrock/gaze-it/cli/gaze"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/screencapture"
)

type captureKind int

const (
	captureArea captureKind = iota
	captureWindow
	captureDisplay
)

// errCanceled は、選んでいる途中で Esc を押したとき。
var errCanceled = errors.New("撮影をやめた")

// takeScreen は、範囲とウィンドウを macOS 標準の操作で選んでもらう。画面全体は、ポインターのある画面を撮る。
func takeScreen(kind captureKind) (*image.RGBA, error) {
	switch kind {
	case captureArea:
		return selectScreen("-i")
	case captureWindow:
		return selectScreen("-i", "-W")
	}
	display := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	return screencapture.Capture(context.Background(), screencapture.DisplaySource(display.ID), screencapture.Options{HideCursor: true})
}

func selectScreen(options ...string) (*image.RGBA, error) {
	folder, err := os.MkdirTemp("", "gaze-it-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(folder)
	path := filepath.Join(folder, "shot.png")
	// -x は音なし、-o はウィンドウの影なし
	output, runErr := exec.Command("/usr/sbin/screencapture", append(options, "-x", "-o", path)...).CombinedOutput()
	picture, err := gaze.ReadPicture(path)
	if !errors.Is(err, fs.ErrNotExist) {
		return picture, err
	}
	// Esc でやめると、何も言わずにファイルを作らない
	if len(output) > 0 {
		return nil, fmt.Errorf("screencapture: %s (%v)", output, runErr)
	}
	return nil, errCanceled
}
