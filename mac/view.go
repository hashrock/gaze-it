package main

import (
	"fmt"
	"image"
	"math"

	"github.com/hashrock/gaze-it/cli/gaze"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	viewAttention = iota
	viewSalience
)

var viewNames = [2]string{
	viewAttention: "最初に目が行く場所",
	viewSalience:  "まわりから浮いている場所",
}

const (
	barHeight     = 48
	captionHeight = 40
	stageMargin   = 12
	guideWidth    = 300
)

// app は画面に出す状態。シグナルは主スレッドだけで変える。
type app struct {
	shot *ui.Signal[*shot]
	view *ui.Signal[int]
	// goal は囲んだ場所、drawing は囲んでいる途中の場所
	goal, drawing *ui.Signal[*gaze.Area]
	guideOpen     *ui.Signal[bool]

	// ここから下は、テストで差し替える
	background func(work func())
	onMain     func(apply func())
	capture    func(captureKind)
	open       func()
	openFile   func(path string)
	paste      func()
	save       func()
	hide       func()
	// resize は、中身に合わせてウィンドウの大きさを直す
	resize func()
}

func newApp() *app {
	return &app{
		shot:      ui.NewSignal[*shot](nil),
		view:      ui.NewSignal(viewAttention),
		goal:      ui.NewSignal[*gaze.Area](nil),
		drawing:   ui.NewSignal[*gaze.Area](nil),
		guideOpen: ui.NewSignal(false),
	}
}

// load は、画像をすぐに見せ、解析が終わったら色分けを重ねる。scale は、1 ポイントあたりの画素の数。
func (a *app) load(picture *image.RGBA, scale float64) {
	size := picture.Rect.Size()
	loaded := &shot{
		picture: picture,
		size:    image.Pt(int(float64(size.X)/scale), int(float64(size.Y)/scale)),
		bitmap:  ui.NewBitmap(picture),
	}
	a.goal.Set(nil)
	a.drawing.Set(nil)
	a.shot.Set(loaded)
	a.background(func() {
		found := analyze(picture)
		a.onMain(func() {
			if a.shot.Peek() == loaded {
				finished := *loaded
				finished.layers = found
				a.shot.Set(&finished)
			}
		})
	})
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
	ui.Shortcut(0, ui.KeyEscape, func() {
		if a.goal.Peek() != nil {
			a.goal.Set(nil)
		} else {
			a.hide()
		}
	})

	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).
		OnFileDrop(func(files []string) { a.openFile(files[0]) }).
		Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				a.bar()
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill), s.Padding(0, stageMargin)).
					Children((&stage{app: a}).view)
				ui.Row().Style(s.Width(s.Fill), s.Height(captionHeight), s.Shrink(0), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(a.caption).Style(muted)
				})
			})
			ui.Show(a.guideOpen, a.guide)
		})
}

// bar は、タイトルバーを兼ねる。
func (a *app) bar() {
	controls := ui.Current().TitleBar()
	ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
		return s.Of(s.Width(s.Fill), s.Height(barHeight), s.Shrink(0), s.Gap(6), s.Align(s.Center),
			s.Padding(0, stageMargin, 0, controls.Get().Left+stageMargin))
	})).Children(func() {
		ui.Segmented(a.view, viewNames[:]...).Label("見え方")
		ui.Spacer()
		ui.Button("撮る").OnClick(func() { a.capture(captureArea) })
		ui.Button("…").Label("その他").Menu(func(m *ui.Menu) {
			current := a.shot.Peek()
			m.Item("画像を保存…").Shortcut(ui.Cmd, ui.KeyS).Disabled(current == nil || current.layers == nil).OnClick(a.save)
			m.Item("画像を開く…").Shortcut(ui.Cmd, ui.KeyO).OnClick(a.open)
			m.Separator()
			m.Item("読み方と直し方").Checked(a.guideOpen.Peek()).OnClick(a.toggleGuide)
		})
	})
}

func (a *app) toggleGuide() {
	a.guideOpen.Set(!a.guideOpen.Peek())
	a.resize()
}

// caption は、いま見ているものの読み方を 1 行で言う。
func (a *app) caption() string {
	current, view, goal := a.shot.Get(), a.view.Get(), a.goal.Get()
	switch {
	case current == nil:
		return ""
	case current.layers == nil:
		return "解析中…"
	case view == viewSalience:
		return "押してほしいものだけが浮いていますか?"
	case goal == nil:
		return "見つけてほしいものを、ドラッグで囲む"
	}
	return describeGoal(gaze.GoalOutlook(current.layers.views[viewAttention].plane, *goal))
}

func describeGoal(found gaze.Outlook, ok bool) string {
	if !ok {
		return "文字が見当たらないので、推定できません"
	}
	people := "10% 未満"
	if found.SeenWithin3s >= 0.1 {
		people = fmt.Sprintf("約 %.0f%%", math.Round(found.SeenWithin3s*10)*10)
	}
	text := "3 秒以内に見る人は " + people
	if len(found.Ahead) > 0 {
		text += "。丸の場所が先に目に入りそう"
	}
	return text
}
