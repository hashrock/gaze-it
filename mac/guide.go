package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type source struct{ label, url string }

type goalLook int

const (
	filled goalLook = iota
	asImage
	asText
)

// sketch は画面の略図。四角は {x, y, 幅, 高さ} で、全体は 80×50。
type sketch struct {
	goal   ui.Rect
	others []ui.Rect
	// loud なら、ゴール以外も同じくらい強い色にする
	loud bool
	look goalLook
}

type tip struct {
	title, finding, reflectedIn string
	before, after               sketch
	sources                     []source
}

var (
	buscher  = source{"Buscher et al. (2009)", "https://doi.org/10.1145/1518701.1518705"}
	ueyes    = source{"Jiang et al. (2023)", "https://arxiv.org/abs/2402.05202"}
	djamasbi = source{"Djamasbi et al. (2010)", "https://doi.org/10.1016/j.ijhcs.2009.12.006"}
	wolfe    = source{"Wolfe & Horowitz (2017)", "https://doi.org/10.1038/s41562-017-0058"}

	lines    = []ui.Rect{{X: 6, Y: 20, W: 40, H: 4}, {X: 6, Y: 28, W: 34, H: 4}, {X: 6, Y: 36, W: 38, H: 4}}
	longText = []ui.Rect{{X: 6, Y: 28, W: 66, H: 4}, {X: 6, Y: 36, W: 58, H: 4}}
	grid     = []ui.Rect{{X: 6, Y: 8, W: 18, H: 14}, {X: 31, Y: 8, W: 18, H: 14}, {X: 6, Y: 28, W: 18, H: 14}, {X: 31, Y: 28, W: 18, H: 14}, {X: 56, Y: 28, W: 18, H: 14}}

	loudColors = []s.Color{s.Hex("#fb923c"), s.Hex("#fb7185"), s.Hex("#34d399"), s.Hex("#a78bfa"), s.Hex("#fbbf24")}
)

// tips の文章と略図は web/src/Guide.tsx と同じ。
var tips = []tip{
	{
		title:       "左上に寄せる",
		finding:     "Web で何かを探す人は、左上を早く見ました。右側を見るまでには約 3 秒かかりました。",
		reflectedIn: "「最初に目が行く場所」に出る",
		before:      sketch{goal: ui.Rect{X: 58, Y: 38, W: 16, H: 7}, others: lines},
		after:       sketch{goal: ui.Rect{X: 6, Y: 7, W: 16, H: 7}, others: lines},
		sources:     []source{buscher, ueyes},
	},
	{
		title:       "大きくする",
		finding:     "Web の部品がどれだけ見られるかに、最も強く関わったのは大きさでした。",
		reflectedIn: "「最初に目が行く場所」に出る",
		before:      sketch{goal: ui.Rect{X: 6, Y: 8, W: 12, H: 5}, others: lines},
		after:       sketch{goal: ui.Rect{X: 6, Y: 5, W: 44, H: 11}, others: lines},
		sources:     []source{buscher},
	},
	{
		title:       "短い言葉で見せる",
		finding:     "文字は画像より見られやすい傾向でした。ただし、長い文章のかたまりは最初に見られにくいものでした。",
		reflectedIn: "一部だけ出る(長い文章も強く出る)",
		before:      sketch{goal: ui.Rect{X: 6, Y: 7, W: 34, H: 14}, others: longText, look: asImage},
		after:       sketch{goal: ui.Rect{X: 6, Y: 7, W: 34, H: 14}, others: longText, look: asText},
		sources:     []source{ueyes, djamasbi},
	},
	{
		title:       "1 つだけ違う見た目にする",
		finding:     "まわりと違い、まわりどうしが似ているほど目立ちます。色・大きさ・向き・動きの違いが効きます。",
		reflectedIn: "色と向きは「まわりから浮いている場所」に出る",
		before:      sketch{goal: ui.Rect{X: 56, Y: 8, W: 18, H: 14}, others: grid, loud: true},
		after:       sketch{goal: ui.Rect{X: 56, Y: 8, W: 18, H: 14}, others: grid},
		sources:     []source{wolfe},
	},
	{
		title:       "ありそうな場所に置く",
		finding:     "目的がある人は、目立つものより、ありそうな場所や知っている特徴を手がかりに探します。",
		reflectedIn: "gaze-it では測れない",
		before: sketch{goal: ui.Rect{X: 32, Y: 20, W: 14, H: 7}, others: []ui.Rect{
			{X: 6, Y: 8, W: 40, H: 4}, {X: 6, Y: 34, W: 30, H: 4}}},
		after: sketch{goal: ui.Rect{X: 58, Y: 38, W: 16, H: 7}, others: []ui.Rect{
			{X: 6, Y: 8, W: 40, H: 4}, {X: 6, Y: 16, W: 30, H: 4}, {X: 6, Y: 24, W: 36, H: 4}, {X: 38, Y: 38, W: 16, H: 7}}},
		sources: []source{wolfe},
	},
}

// guide は、画面の丸を見ながら読めるように、画像の横に出す。
func (a *app) guide() {
	ui.ScrollView().Style(s.Width(320), s.Shrink(0), s.Background(s.Palette.Surface)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(20)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text("見られる順位を変えるには").Style(bold, s.Grow(1))
				ui.Button("閉じる").OnClick(func() { a.guideOpen.Set(false) })
			})
			ui.Text("青が見つけてほしいものです。先に見られては困るものには、逆のことをします。").Style(muted)
			for _, t := range tips {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Text(t.title).Style(bold)
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						t.before.view()
						ui.Text("→").Style(muted)
						t.after.view()
					})
					ui.Text(t.finding)
					ui.Text(t.reflectedIn).Style(small, muted)
					ui.Row().Style(s.Gap(10)).Children(func() {
						for _, from := range t.sources {
							ui.Link(from.label, from.url).Style(small)
						}
					})
				})
			}
			ui.Text("論文で見られた傾向です。変えたら、もう一度撮って比べてください。").Style(small, muted)
		})
	})
}

func (k sketch) view() {
	ui.Box().AccessHidden(true).
		Style(s.Grow(1), s.Basis(0), s.AspectRatio(80.0/50), s.Radius(6), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			unit := r.W / 80
			place := func(b ui.Rect) ui.Rect {
				return ui.Rect{X: r.X + b.X*unit, Y: r.Y + b.Y*unit, W: b.W * unit, H: b.H * unit}
			}
			for i, other := range k.others {
				color := s.Palette.TextMuted.Alpha(0.25)
				if k.loud {
					color = loudColors[i%len(loudColors)]
				}
				p.Fill(place(other), color, 1.5*unit)
			}
			goal := place(k.goal)
			if k.look == asText {
				label := p.ShapeText("今すぐ試す", s.Of(s.FontSize(8*unit), s.FontWeight(s.Bold)), 0)
				p.Text(label, goal.X, goal.Y+(goal.H-label.Height)/2, blue)
				return
			}
			p.Fill(goal, blue, 1.5*unit)
			if k.look == asImage {
				at := func(x, y float32) (float32, float32) { return goal.X + x*unit, goal.Y + y*unit }
				cx, cy := at(9, 5)
				p.FillPath((&ui.Path{}).Circle(cx, cy, 2*unit), white.Alpha(0.8))
				hills := &ui.Path{}
				hills.MoveTo(at(5, 12))
				for _, c := range [][2]float32{{13, 6}, {18, 10}, {23, 4}, {30, 12}} {
					hills.LineTo(at(c[0], c[1]))
				}
				p.FillPath(hills.Close(), white.Alpha(0.8))
			}
		})
}

// aboutPanel の文章は web/src/About.tsx と同じ。
func aboutPanel(panel ui.Element) {
	panel.Style(s.Width(320), s.Padding(16), s.Gap(10))
	ui.Text("どのくらい当たる?").Style(bold)
	ui.Text("「3 秒以内に見る人」は、平均するとよく合いますが、画面によって 20% ほどずれます。小さいものほど低く出ます。")
	ui.Text("丸の場所がゴールより先に見られていたのは、5 回に 4 回でした。")
	ui.Text("目的なしに画面を眺めた人の記録に合わせました。何かを探す人の記録でも、値が高い場所ほど早く見られ、まわりから浮いているものほど早く見つかっていました。").Style(muted)
	ui.Row().Style(s.Gap(10)).Children(func() {
		for _, from := range []source{
			{"UEyes (2023)", "https://doi.org/10.1145/3544548.3581096"},
			{"VSGUI10K (2025)", "https://osf.io/hmg9b/"},
			{"Itti et al. (1998)", "https://doi.org/10.1109/34.730558"},
		} {
			ui.Link(from.label, from.url).Style(small)
		}
	})
}
