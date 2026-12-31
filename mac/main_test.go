package main

import (
	"errors"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hashrock/gaze-it/cli/gaze"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/egoist/mygo/ui"
)

func TestMain(m *testing.M) { os.Exit(apptest.Run(m)) }

// screen は、左上に小さな文字、右下に大きな文字の代わりの縞を置いた画面。
func screen() *image.RGBA {
	picture := image.NewRGBA(image.Rect(0, 0, 1280, 800))
	draw.Draw(picture, picture.Rect, image.White, image.Point{}, draw.Src)
	stripes := func(area image.Rectangle) {
		for x := area.Min.X; x < area.Max.X; x += 8 {
			draw.Draw(picture, image.Rect(x, area.Min.Y, x+4, area.Max.Y), image.Black, image.Point{}, draw.Src)
		}
	}
	stripes(image.Rect(100, 100, 400, 200))
	stripes(image.Rect(1000, 600, 1100, 640))
	draw.Draw(picture, image.Rect(700, 300, 800, 400), image.NewUniform(color.RGBA{220, 30, 30, 255}), image.Point{}, draw.Src)
	return picture
}

// testApp は、裏の仕事もその場で済ませる。
func testApp() *app {
	a := newApp()
	a.background = func(work func()) { work() }
	a.onMain = func(apply func()) { apply() }
	nothing := func() {}
	a.capture = func(captureKind) {}
	a.open, a.paste, a.save, a.hide = nothing, nothing, nothing, nothing
	a.resize = nothing
	a.openFile = func(string) {}
	return a
}

// onPicture は、画像の中の位置を、テスト用の画面の位置に直す。
func onPicture(t *testing.T, tt *ui.Tester, x, y float32) ui.Point {
	t.Helper()
	box, ok := tt.Find("解析中の画像")
	if !ok {
		t.Fatal("画像が出ていない")
	}
	picture := fitted(box, image.Pt(1280, 800))
	return ui.Point{X: picture.X + x*picture.W, Y: picture.Y + y*picture.H}
}

func snapshot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if folder := os.Getenv("GAZE_IT_SNAPSHOTS"); folder != "" {
		if err := gaze.WritePNG(filepath.Join(folder, name+".png"), tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
}

func Test囲むと見る人の割合を出しクリックで消える(t *testing.T) {
	a := testApp()
	tt := ui.NewTester(a.body, 1080, 760)
	a.load(screen(), 1)
	tt.Advance(10 * time.Second)
	snapshot(t, tt, "tour")
	if !tt.HasText("ドラッグで囲む") {
		t.Fatalf("囲み方の説明がない: %q", tt.Texts())
	}

	tt.Drag(onPicture(t, tt, 0.77, 0.73), onPicture(t, tt, 0.87, 0.82))
	goal := a.goal.Peek()
	if goal == nil || math.Abs(goal.Left-0.77) > 0.01 || math.Abs(goal.Bottom-0.82) > 0.01 {
		t.Fatalf("囲んだ場所が違う: %+v", goal)
	}
	if !tt.HasText("3 秒以内に見る人は") || !tt.HasText("先に目に入りそう") {
		t.Errorf("結果が違う: %q", tt.Texts())
	}
	if err := tt.Click("その他"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("読み方と直し方"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("左上に寄せる") {
		t.Error("案内が開かない")
	}
	snapshot(t, tt, "goal")

	tt.ClickAt(onPicture(t, tt, 0.5, 0.9))
	if a.goal.Peek() != nil {
		t.Error("クリックで囲みが消えない")
	}
	tt.Drag(onPicture(t, tt, 0.4, 0.8), onPicture(t, tt, 0.5, 0.9))
	if !tt.HasText("文字が見当たらない") {
		t.Errorf("文字のない場所で推定した: %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("追われないシグナルの読み取り: %v", u)
	}
}

func Test浮いている場所では囲めない(t *testing.T) {
	a := testApp()
	tt := ui.NewTester(a.body, 1080, 760)
	a.load(screen(), 1)
	tt.Frame()
	if err := tt.Click(viewNames[viewSalience]); err != nil {
		t.Fatal(err)
	}
	snapshot(t, tt, "salience")
	tt.Drag(onPicture(t, tt, 0.1, 0.1), onPicture(t, tt, 0.4, 0.4))
	if a.goal.Peek() != nil {
		t.Error("囲めてしまう")
	}
	if !tt.HasText("押してほしいものだけ") {
		t.Errorf("読み方が違う: %q", tt.Texts())
	}
}

func Test後から開いた画像の結果だけを出す(t *testing.T) {
	a := testApp()
	var waiting []func()
	a.background = func(work func()) { waiting = append(waiting, work) }
	first, second := screen(), screen()
	a.load(first, 1)
	a.load(second, 1)
	waiting[0]()
	if a.shot.Peek().layers != nil {
		t.Error("前の画像の結果を出した")
	}
	waiting[1]()
	if got := a.shot.Peek(); got.picture != second || got.layers == nil {
		t.Error("後の画像の結果が出ない")
	}
}

func Test輪は順に巡って止まる(t *testing.T) {
	stops := []gaze.Point{{X: 0, Y: 0}, {X: 1, Y: 1}}
	for _, c := range []struct {
		at   time.Duration
		x    float64
		want bool
	}{
		{0, 0, true}, {stayFor, 0, true}, {stayFor + moveFor/2, 0.5, true}, {stayFor + moveFor, 1, true},
		{2*stayFor + moveFor - 1, 1, true}, {2*stayFor + moveFor, 0, false},
	} {
		got, ok := tourPosition(stops, c.at)
		if ok != c.want || math.Abs(got.X-c.x) > 1e-6 {
			t.Errorf("%v: %v %v", c.at, got, ok)
		}
	}
	if _, ok := tourPosition(nil, 0); ok {
		t.Error("巡る場所がないのに動く")
	}
}

// until は、別のゴルーチンの仕事が主スレッドに届くまで待つ。
func until(t *testing.T, what string, done func() bool) {
	t.Helper()
	for range 500 {
		var ok bool
		mygo.RunOnMain(func() { ok = done() })
		if ok {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("終わらない: " + what)
}

func Test常駐して撮り保存する(t *testing.T) {
	d := newDesktop()
	allowed := false
	d.allowed = func() bool { return allowed }
	asked := false
	d.ask = func() bool { asked = true; return true }
	var result error
	d.take = func(captureKind) (*image.RGBA, error) { return screen(), result }
	mygo.RunOnMain(d.ready)

	apptest.AnswerMessage(mygo.MessageResult{Button: 0})
	mygo.RunOnMain(func() { d.capture(captureArea) })
	until(t, "許可の案内", func() bool { return len(apptest.Dialogs()) == 1 })
	until(t, "許可の確認", func() bool { return asked })
	if d.shot.Peek() != nil || d.win.IsVisible() {
		t.Error("許可がないのに撮った")
	}

	allowed, result = true, errCanceled
	mygo.RunOnMain(func() { d.capture(captureArea) })
	until(t, "撮影の取りやめ", func() bool { return !d.capturing })
	if d.win.IsVisible() {
		t.Error("やめたのにウィンドウを出した")
	}

	result = errors.New("壊れた")
	mygo.RunOnMain(func() { d.capture(captureArea) })
	until(t, "失敗の知らせ", func() bool { return len(apptest.Dialogs()) == 2 })
	if d.win.IsVisible() {
		t.Error("見せる結果がないのにウィンドウを出した")
	}

	result = nil
	mygo.RunOnMain(func() { d.capture(captureDisplay) })
	until(t, "解析", func() bool { return d.shot.Peek() != nil && d.shot.Peek().layers != nil })
	if !d.win.IsVisible() {
		t.Error("撮った画面を見せない")
	}

	path := filepath.Join(t.TempDir(), "out.png")
	apptest.AnswerSave(path)
	mygo.RunOnMain(func() {
		d.goal.Set(&gaze.Area{Left: 0.77, Top: 0.73, Right: 0.87, Bottom: 0.82})
		d.save()
	})
	until(t, "保存", func() bool { _, err := gaze.ReadPicture(path); return err == nil })
	saved, _ := gaze.ReadPicture(path)
	if saved.Rect.Size() != image.Pt(1280, 800) {
		t.Errorf("大きさが違う: %v", saved.Rect)
	}
	if edge := saved.RGBAAt(984, 600); edge.B < 200 || edge.R > 80 {
		t.Errorf("囲みの青い枠がない: %v", edge)
	}
	snapshotSaved(t, saved)
}

func snapshotSaved(t *testing.T, saved *image.RGBA) {
	if folder := os.Getenv("GAZE_IT_SNAPSHOTS"); folder != "" {
		if err := gaze.WritePNG(filepath.Join(folder, "saved.png"), saved); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEscで囲みを消しもう一度で閉じる(t *testing.T) {
	a := testApp()
	hidden := false
	a.hide = func() { hidden = true }
	tt := ui.NewTester(a.body, 1080, 760)
	a.load(screen(), 1)
	a.goal.Set(&gaze.Area{Left: 0.1, Top: 0.1, Right: 0.3, Bottom: 0.3})
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if a.goal.Peek() != nil || hidden {
		t.Error("囲みだけを消さない")
	}
	tt.Key(0, ui.KeyEscape)
	if !hidden {
		t.Error("閉じない")
	}
}

func Testウィンドウは画像に合わせ画面からはみ出さない(t *testing.T) {
	screen := mygo.Rectangle{X: 100, Y: 30, Width: 1600, Height: 1000}
	for _, c := range []struct {
		picture       image.Point
		width, height int
	}{
		{image.Pt(900, 500), 900 + 2*stageMargin, 500 + barHeight + captionHeight},
		{image.Pt(50, 20), minWidth, minHeight},
	} {
		got := windowBounds(c.picture, 0, screen)
		if got.Width != c.width || got.Height != c.height {
			t.Errorf("%v: %v", c.picture, got)
		}
	}
	for _, picture := range []image.Point{{X: 1600, Y: 1000}, {X: 300, Y: 5000}, {X: 9000, Y: 100}} {
		if got := windowBounds(picture, guideWidth, screen); got.X < 100 || got.Y < 30 || got.Width > 1360 || got.Height > 850 {
			t.Errorf("%v がはみ出す: %v", picture, got)
		}
	}
}

func Test貼り付けた画像を開く(t *testing.T) {
	pasted := 0
	a := testApp()
	a.paste = func() { pasted++ }
	ui.NewTester(a.body, 1080, 760).Key(ui.Cmd, ui.KeyV)
	if pasted != 1 {
		t.Error("⌘V で貼り付けない")
	}

	path := filepath.Join(t.TempDir(), "shot.png")
	if err := gaze.WritePNG(path, screen()); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	d := newDesktop()
	mygo.RunOnMain(d.ready)
	if err := mygo.Clipboard.WriteImage(data); err != nil {
		t.Fatal(err)
	}
	mygo.RunOnMain(d.paste)
	until(t, "貼り付け", func() bool { return d.shot.Peek() != nil && d.shot.Peek().layers != nil })
}
