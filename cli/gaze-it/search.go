package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"io"
	"math"

	"github.com/hashrock/gaze-it/cli/gaze"
)

const searchUsage = `使い方: gaze-it search <画像> --target 名前=x,y,幅,高さ [--target ...] [--json] [--out 重ねた画像.png]

  探しているものと同じ色の、紛らわしい候補を数える。
  --target  探しているもの。画像の画素で指定する。何度でも書ける。名前は省ける
  --json    結果を JSON で出す
  --out     目標を青、候補を赤の枠で囲んだ PNG を書き出す
`

const (
	searchLongSide = 960
	sameColor      = 15 // Lab での距離がこれより近ければ同じ色
	edgeContrast   = 10
	minPart        = 5
	surroundRadius = 4
)

type targetReport struct {
	Name       string `json:"name"`
	Box        box    `json:"box"`
	SameColor  int    `json:"sameColor"`
	Candidates []box  `json:"candidates"`
	// 目標の色を探す人にとっての目立ち方。画面の平均が 1
	Standout float64 `json:"standout"`
}

type searchReport struct {
	Width   int            `json:"width"`
	Height  int            `json:"height"`
	Targets []targetReport `json:"targets"`
}

func runSearch(args []string, stdout io.Writer) error {
	var wanted namedBoxes
	flags := flag.NewFlagSet("gaze-it search", flag.ContinueOnError)
	flags.Var(&wanted, "target", "")
	asJSON := flags.Bool("json", false, "")
	out := flags.String("out", "", "")
	paths, err := parseAnywhere(flags, args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, searchUsage)
		return nil
	} else if err != nil {
		return fmt.Errorf("%w\n\n%s", err, searchUsage)
	}
	if len(paths) != 1 || len(wanted) == 0 {
		return fmt.Errorf("画像 1 枚と、--target を 1 つ以上指定してください\n\n%s", searchUsage)
	}

	picture, err := gaze.ReadPicture(paths[0])
	if err != nil {
		return fmt.Errorf("画像を読めません: %w", err)
	}
	width, height := picture.Rect.Dx(), picture.Rect.Dy()
	screen := newSearchScreen(picture)
	result := searchReport{Width: width, Height: height}
	var targets, candidates []gaze.Area
	for i, w := range wanted {
		if w.name == "" {
			w.name = fmt.Sprintf("目標%d", i+1)
		}
		target, err := w.within(width, height)
		if err != nil {
			return err
		}
		found := screen.sameColorAs(target)
		entry := targetReport{Name: w.name, Box: w.box, SameColor: len(found), Candidates: []box{},
			Standout: math.Round(screen.standout(target)*10) / 10}
		for _, a := range found {
			left, top := math.Round(a.Left*float64(width)), math.Round(a.Top*float64(height))
			entry.Candidates = append(entry.Candidates, box{left, top,
				math.Round(a.Right*float64(width)) - left, math.Round(a.Bottom*float64(height)) - top})
		}
		result.Targets = append(result.Targets, entry)
		targets = append(targets, target)
		candidates = append(candidates, found...)
	}

	if *out != "" {
		marked := gaze.ClonePicture(picture)
		for _, a := range candidates {
			gaze.PaintFrame(marked, a, gaze.HeatColor)
		}
		for _, a := range targets {
			gaze.PaintFrame(marked, a, gaze.GoalColor)
		}
		if err := gaze.WritePNG(*out, marked); err != nil {
			return fmt.Errorf("画像を書き出せません: %w", err)
		}
	}
	if *asJSON {
		return writeJSON(stdout, result)
	}
	fmt.Fprintf(stdout, "画像: %d×%d\n", width, height)
	for _, t := range result.Targets {
		fmt.Fprintf(stdout, "\n%s: 同じ色の候補 %d 個\n", t.Name, t.SameColor)
		if t.SameColor > 0 {
			spots := make([]spot, len(t.Candidates))
			for i, b := range t.Candidates {
				spots[i] = spot{int(b.X + b.Width/2), int(b.Y + b.Height/2)}
			}
			fmt.Fprintf(stdout, "  場所(中心): %s\n", joinSpots(spots))
		}
	}
	return nil
}

type searchPart struct {
	bounds image.Rectangle
	color  labColor
}

type searchScreen struct {
	img   gaze.RGBImage
	lab   []labColor
	parts []searchPart
	page  labColor
	// すぐまわりの平均の色
	surround []labColor
}

func newSearchScreen(picture *image.RGBA) searchScreen {
	width, height := picture.Rect.Dx(), picture.Rect.Dy()
	scale := math.Min(1, searchLongSide/float64(max(width, height)))
	fit := func(side int) int { return max(1, int(math.RoundToEven(float64(side)*scale))) }
	s := searchScreen{img: gaze.ShrinkCrisply(picture, fit(width), fit(height))}
	s.lab = make([]labColor, s.img.Width*s.img.Height)
	for i := range s.lab {
		s.lab[i] = toLab(float64(s.img.Data[i*3]), float64(s.img.Data[i*3+1]), float64(s.img.Data[i*3+2]))
	}
	s.page = mainColor(s.img, s.bounds(), nil)
	s.surround = s.blurred()
	_, regions := s.partMask().label()
	for _, r := range regions {
		if min(r.bounds.Dx(), r.bounds.Dy()) >= minPart {
			s.parts = append(s.parts, searchPart{r.bounds, mainColor(s.img, r.bounds, nil)})
		}
	}
	return s
}

func (s searchScreen) bounds() image.Rectangle { return image.Rect(0, 0, s.img.Width, s.img.Height) }

func (s searchScreen) pixelsOf(a gaze.Area) image.Rectangle {
	w, h := float64(s.img.Width), float64(s.img.Height)
	left, top := int(a.Left*w), int(a.Top*h)
	return image.Rect(left, top, max(left+1, int(math.Ceil(a.Right*w))), max(top+1, int(math.Ceil(a.Bottom*h)))).Intersect(s.bounds())
}

// standout は、目標に近い色ほど強めた、すぐまわりとの色の差。目標の平均が画面の平均の何倍か。
func (s searchScreen) standout(target gaze.Area) float64 {
	inTarget := s.pixelsOf(target)
	color := mainColor(s.img, inTarget, nil)
	var inside, all float64
	for at, c := range s.lab {
		fromTarget := c.distance(color) / sameColor
		v := math.Exp(-fromTarget*fromTarget/2) * c.distance(s.surround[at])
		all += v
		if image.Pt(at%s.img.Width, at/s.img.Width).In(inTarget) {
			inside += v
		}
	}
	if all == 0 {
		return 0
	}
	return inside / float64(inTarget.Dx()*inTarget.Dy()) / (all / float64(len(s.lab)))
}

// blurred は、縦横 surroundRadius 画素までの平均の色。端の外は最も近い画素で延長する。
func (s searchScreen) blurred() []labColor {
	w, h := s.img.Width, s.img.Height
	along := func(from []labColor, neighbor func(x, y, offset int) int) []labColor {
		out := make([]labColor, len(from))
		for at := range out {
			for offset := -surroundRadius; offset <= surroundRadius; offset++ {
				for i, v := range from[neighbor(at%w, at/w, offset)] {
					out[at][i] += v / (2*surroundRadius + 1)
				}
			}
		}
		return out
	}
	rows := along(s.lab, func(x, y, offset int) int { return y*w + min(w-1, max(0, x+offset)) })
	return along(rows, func(x, y, offset int) int { return min(h-1, max(0, y+offset))*w + x })
}

// sameColorAs は、主な色が目標と同じ部品と、目標の色で塗られた領域を合わせる。重なりは 1 個にする。
func (s searchScreen) sameColorAs(target gaze.Area) []gaze.Area {
	w, h := float64(s.img.Width), float64(s.img.Height)
	left, top, right, bottom := target.Left*w, target.Top*h, target.Right*w, target.Bottom*h
	inTarget := s.pixelsOf(target)
	color := mainColor(s.img, inTarget, nil)

	var found []image.Rectangle
	for _, p := range s.parts {
		b := p.bounds
		x, y := center(b)
		inside := x > left && x < right && y > top && y < bottom
		around := float64(b.Min.X) <= left && float64(b.Min.Y) <= top && float64(b.Max.X) >= right && float64(b.Max.Y) >= bottom
		if !inside && !around && p.color.distance(color) < sameColor {
			found = append(found, b)
		}
	}
	// 地の色と同じなら、塗られた領域は余白なので数えない
	if s.page.distance(color) >= sameColor {
		for _, b := range s.paintedRegions(color, inTarget) {
			x, y := center(b)
			known := false
			for _, f := range found {
				known = known || float64(f.Min.X) <= x && x <= float64(f.Max.X) && float64(f.Min.Y) <= y && y <= float64(f.Max.Y)
			}
			if !known {
				found = append(found, b)
			}
		}
	}
	areas := make([]gaze.Area, len(found))
	for i, b := range found {
		areas[i] = gaze.Area{Left: float64(b.Min.X) / w, Top: float64(b.Min.Y) / h, Right: float64(b.Max.X) / w, Bottom: float64(b.Max.Y) / h}
	}
	return areas
}

// paintedRegions は、1 色で塗られ、ふちがはっきりした領域。写真の一部のように色がなだらかに変わるものは除く。
func (s searchScreen) paintedRegions(color labColor, except image.Rectangle) []image.Rectangle {
	near := newMask(s.img.Width, s.img.Height)
	for i, c := range s.lab {
		inTarget := image.Pt(i%near.width, i/near.width).In(except)
		near.data[i] = !inTarget && c.distance(color) < sameColor
	}
	labels, regions := near.label()
	var painted []image.Rectangle
	for i, r := range regions {
		b := r.bounds
		if min(b.Dx(), b.Dy()) < minPart-1 || max(b.Dx(), b.Dy()) < 8 || float64(r.count)/float64(b.Dx()*b.Dy()) < 0.5 {
			continue
		}
		member := func(at int) bool { return labels[at] == i+1 }
		main := mainColor(s.img, b, member)
		flat := s.fraction(b, member, func(at int) bool { return s.lab[at].distance(main) < 3 })
		window := b.Inset(-2).Intersect(s.bounds())
		// 領域からちょうど 2 画素離れたふち
		rim := func(at int) bool { return s.stepsTo(at, window, member) == 2 }
		sharp := s.fraction(window, rim, func(at int) bool { return s.lab[at].distance(color) > 2*sameColor })
		if flat >= 0.7 && sharp >= 0.6 {
			painted = append(painted, b)
		}
	}
	return painted
}

// fraction は、対象の画素のうち条件に合う割合。対象がなければ 1。
func (s searchScreen) fraction(b image.Rectangle, member, matches func(at int) bool) float64 {
	var all, matched float64
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			at := y*s.img.Width + x
			if !member(at) {
				continue
			}
			all++
			if matches(at) {
				matched++
			}
		}
	}
	if all == 0 {
		return 1
	}
	return matched / all
}

// stepsTo は、上下左右に何歩で領域に届くか。2 歩で届かなければ 3。
func (s searchScreen) stepsTo(at int, window image.Rectangle, member func(at int) bool) int {
	x, y := at%s.img.Width, at/s.img.Width
	nearest := 3
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			steps := max(dx, -dx) + max(dy, -dy)
			if steps < nearest && image.Pt(x+dx, y+dy).In(window) && member((y+dy)*s.img.Width+x+dx) {
				nearest = steps
			}
		}
	}
	return nearest
}

// mainColor は、最も多い色。16 段階に丸めて最も多い組を選び、その平均を返す。
func mainColor(m gaze.RGBImage, b image.Rectangle, member func(at int) bool) labColor {
	var counts [4096]int
	var sums [4096][3]int
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			at := y*m.Width + x
			if member != nil && !member(at) {
				continue
			}
			r, g, b := int(m.Data[at*3]), int(m.Data[at*3+1]), int(m.Data[at*3+2])
			key := r>>4<<8 | g>>4<<4 | b>>4
			counts[key]++
			sums[key][0] += r
			sums[key][1] += g
			sums[key][2] += b
		}
	}
	most := 0
	for key, count := range counts {
		if count > counts[most] {
			most = key
		}
	}
	count := float64(counts[most])
	return toLab(float64(sums[most][0])/count, float64(sums[most][1])/count, float64(sums[most][2])/count)
}

// partMask は、まわりと色が違う画素を、少し離れていてもつないで部品にする。
func (s searchScreen) partMask() mask {
	// 縁の外は空とみなす。閉じる処理が縁で欠けないよう、つなぐ距離より広く余白をとる
	const gap, pad = 6, 7
	w, h := s.img.Width, s.img.Height
	edges := newMask(w+2*pad, h+2*pad)
	mark := func(at int) { edges.data[(at/w+pad)*edges.width+at%w+pad] = true }
	for at := range s.lab {
		if at%w > 0 && s.lab[at].distance(s.lab[at-1]) > edgeContrast {
			mark(at)
			mark(at - 1)
		}
		if at >= w && s.lab[at].distance(s.lab[at-w]) > edgeContrast {
			mark(at)
			mark(at - w)
		}
	}
	closed := edges.spread(true, -gap, gap, 1).spread(true, -1, 2, edges.width).
		spread(false, -gap, gap, 1).spread(false, -2, 1, edges.width)
	parts := newMask(w, h)
	for at := range parts.data {
		parts.data[at] = closed.data[(at/w+pad)*closed.width+at%w+pad]
	}
	return parts.fillHoles()
}

func center(b image.Rectangle) (x, y float64) {
	return float64(b.Min.X+b.Max.X) / 2, float64(b.Min.Y+b.Max.Y) / 2
}

type labColor [3]float64

func (c labColor) distance(d labColor) float64 {
	l, a, b := c[0]-d[0], c[1]-d[1], c[2]-d[2]
	return math.Sqrt(l*l + a*a + b*b)
}

func toLab(r, g, b float64) labColor {
	linear := func(v float64) float64 {
		if v /= 255; v > 0.04045 {
			return math.Pow((v+0.055)/1.055, 2.4)
		}
		return v / 12.92
	}
	curve := func(v float64) float64 {
		if v > 0.008856 {
			return math.Cbrt(v)
		}
		return 7.787*v + 16./116
	}
	r, g, b = linear(r), linear(g), linear(b)
	x := curve((0.4124*r + 0.3576*g + 0.1805*b) / 0.9505)
	y := curve(0.2126*r + 0.7152*g + 0.0722*b)
	z := curve((0.0193*r + 0.1192*g + 0.9505*b) / 1.089)
	return labColor{116*y - 16, 500 * (x - y), 200 * (y - z)}
}
