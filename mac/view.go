package main

import (
	"fmt"
	"image"
	"log"
	"math"

	"github.com/hashrock/gaze-it/cli/gaze"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	viewAttention = iota
	viewSalience
)

var views = [2]struct{ name, use string }{
	viewAttention: {"最初に目が行く場所", "初めて開いた人に、何の画面かが伝わるかを見ます。"},
	viewSalience:  {"まわりから浮いている場所", "浮かせるのは、押してほしいものだけにします。"},
}

// app は画面に出す状態。シグナルは主スレッドだけで変える。
type app struct {
	shot *ui.Signal[*shot]
	view *ui.Signal[int]
	// goal は囲んだ場所、drawing は囲んでいる途中の場所
	goal, drawing *ui.Signal[*gaze.Area]
	problem       *ui.Signal[string]
	guideOpen     *ui.Signal[bool]
	aboutOpen     *ui.Signal[bool]
	dropping      *ui.Signal[bool]

	// ここから下は、テストで差し替える
	background func(work func())
	onMain     func(apply func())
	capture    func(captureKind)
	open       func()
	openFile   func(path string)
	paste      func()
	save       func()
	hide       func()
}

func newApp() *app {
	return &app{
		shot:      ui.NewSignal[*shot](nil),
		view:      ui.NewSignal(viewAttention),
		goal:      ui.NewSignal[*gaze.Area](nil),
		drawing:   ui.NewSignal[*gaze.Area](nil),
		problem:   ui.NewSignal(""),
		guideOpen: ui.NewSignal(false),
		aboutOpen: ui.NewSignal(false),
		dropping:  ui.NewSignal(false),
	}
}

// load は、画像をすぐに見せ、解析が終わったら色分けを重ねる。
func (a *app) load(picture *image.RGBA) {
	loaded := &shot{picture: picture, bitmap: ui.NewBitmap(picture)}
	a.problem.Set("")
	a.goal.Set(nil)
	a.drawing.Set(nil)
	a.shot.Set(loaded)
	a.background(func() {
		found := analyze(picture)
		a.onMain(func() {
			if a.shot.Peek() == loaded {
				a.shot.Set(&shot{loaded.picture, loaded.bitmap, found})
			}
		})
	})
}

// fail は、画面には言葉だけを出し、原因はログに残す。
func (a *app) fail(message string, err error) {
	log.Println(message+":", err)
	a.problem.Set(message)
}

var (
	muted = s.TextColor(s.Palette.TextMuted)
	small = s.FontSize(12)
	bold  = s.FontWeight(s.Semibold)
)

func (a *app) body() {
	ui.Shortcut(ui.Cmd, ui.KeyO, a.open)
	ui.Shortcut(ui.Cmd, ui.KeyV, a.paste)
	ui.Shortcut(ui.Cmd, ui.KeyS, a.save)
	ui.Shortcut(ui.Cmd, ui.KeyW, a.hide)

	// 失敗の知らせは、次の操作をしたら消す
	clear := func() { a.problem.Set("") }
	ui.Watch(a.view.Get, func(_, _ int) { clear() })
	ui.Watch(a.goal.Get, func(_, _ *gaze.Area) { clear() })

	hasShot := func() bool { return a.shot.Get() != nil }
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).
		OnFileDrop(func(files []string) { a.openFile(files[0]) }).
		OnFileDragOver(a.dropping.Set).
		DrawOver(func(p *ui.Painter, r ui.Rect) {
			if a.dropping.Peek() {
				p.Border(ui.Rect{X: r.X + 6, Y: r.Y + 6, W: r.W - 12, H: r.H - 12}, blue, 2, 6)
			}
		}).
		Children(func() {
			ui.Show(hasShot, a.toolbar)
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(16), s.Gap(12), s.Align(s.Center)).Children(func() {
					ui.Show(hasShot, func() {
						(&stage{app: a}).view()
						a.status()
					}, a.welcome)
				})
				ui.Show(a.guideOpen, a.guide)
			})
		})
}

func (a *app) toolbar() {
	ui.Column().Style(s.Width(s.Fill), s.Padding(12, 16), s.Gap(8), s.Background(s.Palette.Surface)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Segmented(a.view, views[viewAttention].name, views[viewSalience].name).Label("見え方")
			ui.Spacer()
			ui.Button("撮り直す").OnClick(func() { a.capture(captureArea) })
			ui.Button("画像を開く…").OnClick(a.open)
			ui.Button("画像を保存…").Disabled(func() bool { return a.shot.Get().layers == nil }).OnClick(a.save)
			about := ui.Button("?").Label("どのくらい当たる?").OnClick(func() { a.aboutOpen.Set(!a.aboutOpen.Peek()) })
			ui.Popover(about, a.aboutOpen, aboutPanel)
		})
		ui.Text(func() string { return views[a.view.Get()].use }).Style(muted)
	})
	ui.Divider()
}

func (a *app) welcome() {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(14)).Children(func() {
		ui.Text("見つけてほしいものは、すぐ目に入る?").Style(s.FontSize(20), bold)
		ui.Text("画面を撮るか、画像をドロップ、または貼り付け。画像は外に送りません。").Style(muted)
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.PrimaryButton("範囲を撮る").OnClick(func() { a.capture(captureArea) })
			ui.Button("ウィンドウを撮る").OnClick(func() { a.capture(captureWindow) })
			ui.Button("画面全体を撮る").OnClick(func() { a.capture(captureDisplay) })
			ui.Button("画像を開く…").OnClick(a.open)
		})
		ui.Show(func() bool { return a.problem.Get() != "" }, func() {
			ui.Text(a.problem).Style(s.TextColor(s.Palette.Danger))
		})
	})
}

// status は、いま見ているものの読み方。
func (a *app) status() {
	ui.Row().Style(s.MinHeight(32), s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Dynamic(func() {
			current := a.shot.Get()
			switch problem := a.problem.Get(); {
			case problem != "":
				ui.Text(problem).Style(s.TextColor(s.Palette.Danger))
			case current == nil:
			case current.layers == nil:
				ui.Spinner().Label("解析中")
				ui.Text("解析中…")
			case a.view.Get() == viewSalience:
				ui.Text("押してほしいものより、飾りや広告のほうが浮いていませんか?")
			default:
				goal := a.goal.Get()
				if goal == nil {
					ui.Text("人が見そうな順の一例です。見つけてほしいもの(「保存」ボタンやリストなど)を、ドラッグで囲んでください。")
					return
				}
				found, ok := gaze.GoalOutlook(current.layers.views[viewAttention].plane, *goal)
				ui.Text(describeGoal(found, ok))
				ui.Button("囲みを消す").OnClick(func() { a.goal.Set(nil) })
				if ok {
					ui.Button("順位を変えるには").OnClick(func() { a.guideOpen.Set(!a.guideOpen.Peek()) })
				}
			}
		})
	})
}

func describeGoal(found gaze.Outlook, ok bool) string {
	if !ok {
		return "囲んだ場所に文字が見当たらないので、推定できません。"
	}
	people := "10% 未満"
	if found.SeenWithin3s >= 0.1 {
		people = fmt.Sprintf("約 %.0f%%", math.Round(found.SeenWithin3s*10)*10)
	}
	text := "3 秒以内に見る人は、" + people + "です。"
	if len(found.Ahead) > 0 {
		text += "丸の場所のほうが、先に目に入りそうです。"
	}
	return text
}
