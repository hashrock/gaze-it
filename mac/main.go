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
	// hideDelay は、隠した自分のウィンドウが画面から消えるまで待つ時間
	hideDelay         = 250 * time.Millisecond
	privacySettingURL = "x-apple.systempreferences:com.apple.preference.security?Privacy_ScreenCapture"

	minWidth, minHeight = 580, 320
	// largestShare は、ウィンドウが画面に占めてよい割合
	largestShare = 0.85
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
	d.app.resize = d.resize
	return d
}

func (d *desktop) ready() {
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	d.win = mygo.NewWindow(mygo.WindowOptions{
		Title:          "gaze-it",
		MinWidth:       minWidth,
		MinHeight:      minHeight,
		TitleBarStyle:  mygo.TitleBarHiddenInset,
		TitleBarHeight: barHeight,
		Hidden:         true,
		Content:        ui.View(d.body),
	})
	d.win.OnClose(func(e *mygo.CloseEvent) {
		if !e.Quitting {
			e.PreventDefault()
			d.win.Hide()
		}
	})
	mygo.App.OnActivate(func(bool) { d.showOrCapture() })

	var err error
	d.tray, err = mygo.NewTray(mygo.TrayOptions{
		ID:             "gaze-it",
		Icon:           trayIcon,
		IconIsTemplate: true,
		ToolTip:        "クリックで撮る。右クリックでメニュー",
	})
	if err != nil {
		log.Fatal("メニューバーに置けません: ", err)
	}
	d.tray.SetAccessibilityLabel("gaze-it: 範囲を撮る")
	d.tray.OnClick(func() { d.capture(captureArea) })
	menu := d.menu()
	d.tray.OnRightClick(func() {
		// メニューを付けたままだと、左クリックでも開いてしまう
		d.tray.SetMenu(menu)
		defer d.tray.SetMenu(nil)
		d.tray.PopUpMenu()
	})
}

func (d *desktop) menu() *mygo.Menu {
	item := func(label string, run func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Click: func(*mygo.MenuItem, *mygo.Window) { run() }}
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		item("範囲を撮る", func() { d.capture(captureArea) }),
		item("ウィンドウを撮る", func() { d.capture(captureWindow) }),
		item("画面全体を撮る", func() { d.capture(captureDisplay) }),
		mygo.Separator(),
		item("画像を開く…", d.open),
		item("前の結果を表示", d.showOrCapture),
		mygo.Separator(),
		{Role: mygo.RoleQuit, Label: "gaze-it を終了"},
	})
}

// showOrCapture は、見せる結果がまだなければ撮る。
func (d *desktop) showOrCapture() {
	if d.shot.Peek() == nil {
		d.capture(captureArea)
	} else {
		d.show()
	}
}

// resize は、画像を等倍で収める大きさにして、ポインターのある画面の中央に置く。
func (d *desktop) resize() {
	current := d.shot.Peek()
	if current == nil {
		return
	}
	side := 0
	if d.guideOpen.Peek() {
		side = guideWidth
	}
	d.win.SetBounds(windowBounds(current.size, side, mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint()).WorkArea))
}

func windowBounds(picture image.Point, side int, screen mygo.Rectangle) mygo.Rectangle {
	aroundX, aroundY := 2*stageMargin+side, barHeight+captionHeight
	scale := min(1,
		(float64(screen.Width)*largestShare-float64(aroundX))/float64(picture.X),
		(float64(screen.Height)*largestShare-float64(aroundY))/float64(picture.Y))
	width := max(minWidth+side, int(float64(picture.X)*scale)+aroundX)
	height := max(minHeight, int(float64(picture.Y)*scale)+aroundY)
	return mygo.Rectangle{
		X: screen.X + (screen.Width-width)/2, Y: screen.Y + (screen.Height-height)/2,
		Width: width, Height: height,
	}
}

// present は、新しい画像を見せる。
func (d *desktop) present(picture *image.RGBA, scale float64) {
	d.load(picture, scale)
	d.resize()
	d.show()
}

// fail は、画面には言葉だけを出し、原因はログに残す。
func (d *desktop) fail(message string, err error) {
	log.Println(message+":", err)
	d.background(func() { mygo.Dialog.Error(message, "") })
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
	scale := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint()).ScaleFactor
	d.win.Hide()
	d.background(func() {
		if wasVisible {
			time.Sleep(hideDelay)
		}
		picture, err := d.take(kind)
		d.onMain(func() {
			d.capturing = false
			if err == nil {
				d.present(picture, scale)
				return
			}
			if wasVisible {
				d.show()
			}
			if !errors.Is(err, errCanceled) {
				d.fail("画面を撮れませんでした", err)
			}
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
		return
	}
	d.present(picture, 1)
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
			DefaultPath: "gaze-it-" + viewNames[view] + ".png",
			Filters:     []mygo.FileFilter{{Name: "PNG", Extensions: []string{"png"}}},
		})
		if err == nil && path == "" {
			return
		}
		if err == nil {
			err = gaze.WritePNG(path, marked(current, view, goal))
		}
		if err != nil {
			d.fail("画像を保存できませんでした", err)
		}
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
