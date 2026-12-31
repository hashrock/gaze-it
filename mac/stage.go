package main

import (
	"math"
	"strconv"
	"time"

	"github.com/hashrock/gaze-it/cli/gaze"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	// smallestSide より小さいドラッグは、囲んだのではなくクリックとみなす。画像の幅・高さに対する比
	smallestSide = 0.005

	// 目で追える速さ。人の注視時間を表すものではない
	stayFor = 700 * time.Millisecond
	moveFor = 150 * time.Millisecond

	ringRadius = 22
)

var (
	blue  = s.Hex("#2563eb")
	ink   = s.Hex("#171717")
	white = s.Hex("#ffffff")
)

// stage は、画像に色分けと印を重ね、ドラッグで囲めるようにする。
type stage struct {
	app     *app
	element ui.Element
	// tourStart は、巡る輪を動かし始めた時刻。ゼロなら、次に描くときから動かす
	tourStart time.Time
	// pressed は囲み始めた場所。囲んでいないときは nil
	pressed *gaze.Point
}

func (st *stage) view() {
	a := st.app
	ui.Box().Ref(&st.element).Label("解析中の画像").
		Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill), s.Cursor(func() s.CursorShape {
			if a.view.Get() == viewAttention {
				return s.CursorCrosshair
			}
			return s.CursorDefault
		})).
		Draw(st.draw).OnPointer(st.point)

	ui.Effect(func() {
		a.drawing.Get()
		st.element.Repaint()
	})
	// 画像か見え方が変わるか、囲みが消えたら、最初から巡り直す
	ui.Effect(func() {
		a.shot.Get()
		a.view.Get()
		a.goal.Get()
		st.tourStart = time.Time{}
		st.element.Repaint()
	})
}

// fitted は、box の中央に、縦横比を保って収めた画像の場所。元の大きさより拡大しない。
func fitted(box ui.Rect, width, height int) ui.Rect {
	w, h := float32(width), float32(height)
	scale := min(1, box.W/w, box.H/h)
	return ui.Rect{X: box.X + (box.W-w*scale)/2, Y: box.Y + (box.H-h*scale)/2, W: w * scale, H: h * scale}
}

func (st *stage) point(event ui.PointerEvent) {
	a := st.app
	current := a.shot.Peek()
	if current == nil || a.view.Peek() != viewAttention {
		return
	}
	bounds := st.element.Bounds()
	picture := fitted(ui.Rect{W: bounds.W, H: bounds.H}, current.picture.Rect.Dx(), current.picture.Rect.Dy())
	at := gaze.Point{
		X: clampRatio((event.X - picture.X) / picture.W),
		Y: clampRatio((event.Y - picture.Y) / picture.H),
	}
	switch event.Kind {
	case ui.PointerPress:
		if event.Button == 0 && picture.Contains(ui.Point{X: event.X, Y: event.Y}) {
			st.pressed = &at
		}
	case ui.PointerMove:
		if st.pressed != nil {
			area := areaBetween(*st.pressed, at)
			a.drawing.Set(&area)
		}
	case ui.PointerRelease:
		if st.pressed == nil {
			return
		}
		// 見えていた枠で決める。離したイベントの座標は、ウィンドウの外を指すことがある
		area := a.drawing.Peek()
		if area != nil && min(area.Right-area.Left, area.Bottom-area.Top) < smallestSide {
			area = nil
		}
		st.pressed = nil
		a.drawing.Set(nil)
		a.goal.Set(area)
	case ui.PointerCancel:
		st.pressed = nil
		a.drawing.Set(nil)
	}
}

func clampRatio(ratio float32) float64 { return float64(min(1, max(0, ratio))) }

func areaBetween(a, b gaze.Point) gaze.Area {
	return gaze.Area{Left: min(a.X, b.X), Top: min(a.Y, b.Y), Right: max(a.X, b.X), Bottom: max(a.Y, b.Y)}
}

func (st *stage) draw(p *ui.Painter, box ui.Rect) {
	a := st.app
	current := a.shot.Peek()
	if current == nil {
		return
	}
	picture := fitted(box, current.picture.Rect.Dx(), current.picture.Rect.Dy())
	p.Clip(picture, 8, func() {
		p.Image(current.bitmap, picture, ui.FillBox)
		if current.layers == nil {
			return
		}
		view := a.view.Peek()
		p.Image(current.layers.views[view].heat, picture, ui.FillBox)
		if view != viewAttention {
			return
		}
		drawing := a.drawing.Peek()
		goal := drawing
		if goal == nil {
			goal = a.goal.Peek()
		}
		if goal == nil {
			st.drawTour(p, picture, current.layers.tour)
			return
		}
		if drawing == nil {
			if found, ok := gaze.GoalOutlook(current.layers.views[viewAttention].plane, *goal); ok {
				for _, place := range found.Ahead {
					ring(p, placeIn(picture, place), ink)
				}
			}
		}
		frame := ui.Rect{
			X: picture.X + float32(goal.Left)*picture.W,
			Y: picture.Y + float32(goal.Top)*picture.H,
			W: float32(goal.Right-goal.Left) * picture.W,
			H: float32(goal.Bottom-goal.Top) * picture.H,
		}
		p.Border(ui.Rect{X: frame.X - 2, Y: frame.Y - 2, W: frame.W + 4, H: frame.H + 4}, white, 2, 6)
		p.Border(frame, blue, 3, 4)
	})
	p.Border(picture, s.Palette.Border, 1, 8)
}

func placeIn(picture ui.Rect, place gaze.Point) ui.Point {
	return ui.Point{X: picture.X + float32(place.X)*picture.W, Y: picture.Y + float32(place.Y)*picture.H}
}

func ring(p *ui.Painter, at ui.Point, color s.Color) {
	p.StrokePath((&ui.Path{}).Circle(at.X, at.Y, ringRadius+1), 2, white)
	p.StrokePath((&ui.Path{}).Circle(at.X, at.Y, ringRadius-1.5), 3, color)
}

func arrivalOf(stop int) time.Duration { return time.Duration(stop) * (stayFor + moveFor) }

// tourPosition は、巡り始めてから elapsed たったときの輪の場所。巡り終えたら ok が false になる。
func tourPosition(stops []gaze.Point, elapsed time.Duration) (at gaze.Point, ok bool) {
	if len(stops) == 0 || elapsed < 0 || elapsed >= arrivalOf(len(stops)-1)+stayFor {
		return gaze.Point{}, false
	}
	i := int(elapsed / (stayFor + moveFor))
	moved := elapsed - arrivalOf(i) - stayFor
	if moved <= 0 {
		return stops[i], true
	}
	t := (1 - math.Cos(math.Pi*float64(moved)/float64(moveFor))) / 2
	from, to := stops[i], stops[i+1]
	return gaze.Point{X: from.X + (to.X-from.X)*t, Y: from.Y + (to.Y-from.Y)*t}, true
}

// drawTour は、順に巡る輪を 1 回だけ動かす。通った場所には番号と線が残る。
func (st *stage) drawTour(p *ui.Painter, picture ui.Rect, stops []gaze.Point) {
	if st.tourStart.IsZero() {
		st.tourStart = p.Now()
	}
	elapsed := p.Now().Sub(st.tourStart)
	if p.ReduceMotion() {
		elapsed = arrivalOf(len(stops) + 1)
	}
	at, moving := tourPosition(stops, elapsed)
	if moving {
		p.AnimationFrame()
	}
	appeared := func(stop int) float32 {
		return float32(min(1, max(0, float64(elapsed-arrivalOf(stop))/float64(moveFor))))
	}
	for i := 1; i < len(stops); i++ {
		if alpha := appeared(i); alpha > 0 {
			from, to := placeIn(picture, stops[i-1]), placeIn(picture, stops[i])
			p.StrokePath((&ui.Path{}).MoveTo(from.X, from.Y).LineTo(to.X, to.Y), 2, blue.Alpha(alpha))
		}
	}
	for i, stop := range stops {
		alpha := appeared(i)
		if alpha == 0 {
			continue
		}
		c := placeIn(picture, stop)
		p.FillPath((&ui.Path{}).Circle(c.X, c.Y, 14), white.Alpha(alpha))
		p.FillPath((&ui.Path{}).Circle(c.X, c.Y, 12), blue.Alpha(alpha))
		number := p.ShapeText(strconv.Itoa(i+1), s.Of(s.FontSize(12), s.FontWeight(s.Semibold)), 0)
		p.Text(number, c.X-number.Width/2, c.Y-number.Height/2, white.Alpha(alpha))
	}
	if moving && elapsed > 0 {
		ring(p, placeIn(picture, at), blue)
	}
}
