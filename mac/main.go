// gaze-it の Mac アプリ。メニューバーに常駐し、撮った画面のどこに目が行くかを見せる。
package main

import (
	"bytes"
	_ "embed"
	"errors"
	"image"
	"log"
	"time"

	"github.com/hashrock/gaze-it/cli/gaze"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/screencapture"
	"github.com/egoist/mygo/ui"
)

const (
	captureShortcut = "Alt+Cmd+G"
	// hideDelay は、隠した自分のウィンドウが画面から消えるまで待つ時間
	hideDelay         = 250 * time.Millisecond
	privacySettingURL = "x-apple.systempreferences:com.apple.preference.security?Privacy_ScreenCapture"
)

//go:embed resources/tray.png
var trayIcon []byte

var imageFiles = []mygo.FileFilter{{Name: "画像", Extensions: []string{"png", "jpg", "jpeg", "gif"}}}

// desktop は、画面の状態と macOS をつなぐ。
type desktop struct {
	*app
	win       *mygo.Window
	tray      *mygo.Tray
	capturing bool
	// take は、テストで差し替える
	take func(captureKind) (*image.RGBA, error)
	// allowed は、画面収録を許可されているか。ask は、macOS に確認を出させ、設定の一覧に gaze-it を載せる
	allowed, ask func() bool
}

func newDesktop() *desktop {
	d := &desktop{app: newApp(), take: takeScreen, allowed: screencapture.Access, ask: screencapture.RequestAccess}
	d.background = func(work func()) { go work() }
	d.onMain = func(apply func()) { d.win.Update(apply) }
	d.app.capture = d.capture
	d.app.open = d.open
	d.app.openFile = d.openFile
	d.app.paste = d.paste
	d.app.save = d.save
	d.app.hide = func() { d.win.Hide() }
	return d
}

func (d *desktop) ready() {
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	d.win = mygo.NewWindow(mygo.WindowOptions{
		Title:     "gaze-it",
		Width:     1080,
		Height:    760,
		MinWidth:  760,
		MinHeight: 480,
		StateKey:  "main",
		Hidden:    true,
		Content:   ui.View(d.body),
	})
	d.win.OnClose(func(e *mygo.CloseEvent) {
		if !e.Quitting {
			e.PreventDefault()
			d.win.Hide()
		}
	})
	mygo.App.OnActivate(func(bool) { d.show() })

	item := func(label, keys string, run func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Accelerator: keys, Click: func(*mygo.MenuItem, *mygo.Window) { run() }}
	}
	var err error
	d.tray, err = mygo.NewTray(mygo.TrayOptions{
		ID:             "gaze-it",
		Icon:           trayIcon,
		IconIsTemplate: true,
		ToolTip:        "gaze-it",
		Menu: mygo.NewMenu([]*mygo.MenuItem{
			item("範囲を撮る", captureShortcut, func() { d.capture(captureArea) }),
			item("ウィンドウを撮る", "", func() { d.capture(captureWindow) }),
			item("画面全体を撮る", "", func() { d.capture(captureDisplay) }),
			mygo.Separator(),
			item("画像を開く…", "", d.open),
			item("ウィンドウを表示", "", d.show),
			mygo.Separator(),
			{Role: mygo.RoleQuit, Label: "gaze-it を終了"},
		}),
	})
	if err != nil {
		log.Fatal("メニューバーに置けません: ", err)
	}
	if err := mygo.GlobalShortcut.Register(captureShortcut, func() { d.capture(captureArea) }); err != nil {
		log.Println("ショートカットを登録できません:", err)
	}
}

func (d *desktop) show() {
	d.win.Show()
	d.win.Focus()
}

// capture は、自分のウィンドウを隠してから撮る。
func (d *desktop) capture(kind captureKind) {
	if d.capturing {
		return
	}
	if !d.allowed() {
		d.background(d.explainPermission)
		return
	}
	d.capturing = true
	wasVisible := d.win.IsVisible()
	d.win.Hide()
	d.background(func() {
		if wasVisible {
			time.Sleep(hideDelay)
		}
		picture, err := d.take(kind)
		d.onMain(func() {
			d.capturing = false
			switch {
			case errors.Is(err, errCanceled):
				if wasVisible {
					d.show()
				}
				return
			case err != nil:
				d.fail("画面を撮れませんでした", err)
			default:
				d.load(picture)
			}
			d.show()
		})
	})
}

func (d *desktop) explainPermission() {
	answer, err := mygo.Dialog.Message(mygo.MessageOptions{
		Message: "画面収録の許可が必要です",
		Detail:  "システム設定の「画面収録とシステムオーディオ録音」で gaze-it をオンにして、gaze-it を開き直してください。撮った画面は外に送りません。",
		Buttons: []string{"設定を開く", "あとで"}, CancelButton: 1,
	})
	if err == nil && answer.Button == 0 && !d.ask() {
		err = mygo.Shell.OpenExternal(privacySettingURL)
	}
	if err != nil {
		log.Println("許可の案内を出せません:", err)
	}
}

func (d *desktop) open() {
	d.background(func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: "画像を開く", Filters: imageFiles})
		if err != nil || len(paths) == 0 {
			return
		}
		d.onMain(func() { d.openFile(paths[0]) })
	})
}

func (d *desktop) openFile(path string) {
	picture, err := gaze.ReadPicture(path)
	d.accept(picture, err)
}

// paste は、Finder でコピーしたファイルも受け取る。
func (d *desktop) paste() {
	if files, err := mygo.Clipboard.ReadFiles(); err == nil && len(files) > 0 {
		d.openFile(files[0])
		return
	}
	if data := mygo.Clipboard.ReadImage(); len(data) > 0 {
		picture, err := gaze.DecodePicture(bytes.NewReader(data))
		d.accept(picture, err)
	}
}

func (d *desktop) accept(picture *image.RGBA, err error) {
	if err != nil {
		d.fail("画像として読み込めませんでした", err)
	} else {
		d.load(picture)
	}
	d.show()
}

// save は、元の画像と同じ大きさで、色分けと、囲んだときの印を重ねる。巡る順は一例なので入れない。
func (d *desktop) save() {
	current, view, goal := d.shot.Peek(), d.view.Peek(), d.goal.Peek()
	if current == nil || current.layers == nil {
		return
	}
	d.background(func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      d.win,
			DefaultPath: "gaze-it-" + views[view].name + ".png",
			Filters:     []mygo.FileFilter{{Name: "PNG", Extensions: []string{"png"}}},
		})
		if err == nil && path == "" {
			return
		}
		if err == nil {
			err = gaze.WritePNG(path, marked(current, view, goal))
		}
		d.onMain(func() {
			if err != nil {
				d.fail("画像を保存できませんでした", err)
			} else {
				d.problem.Set("")
			}
		})
	})
}

func marked(current *shot, view int, goal *gaze.Area) *image.RGBA {
	var goals []gaze.Area
	var ahead []gaze.Point
	if view == viewAttention && goal != nil {
		goals = []gaze.Area{*goal}
		if found, ok := gaze.GoalOutlook(current.layers.views[viewAttention].plane, *goal); ok {
			ahead = found.Ahead
		}
	}
	return gaze.Overlay(current.picture, current.layers.views[view].plane, heatOpacity, goals, ahead)
}

func main() {
	d := newDesktop()
	mygo.App.WhenReady(d.ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
