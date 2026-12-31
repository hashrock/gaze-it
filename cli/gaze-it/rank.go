package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"io"
	"math"
	"slices"

	"github.com/hashrock/gaze-it/cli/gaze"
)

const rankUsage = `使い方: gaze-it rank <画像> --item 名前=x,y,幅,高さ --item 名前=x,y,幅,高さ [--item ...] [--json]

  大事な順に並べた部品のうち、見た目の強さ(濃さ × 線の太さ)がその順と食い違う組を出す。
  --item  部品。大事なものから順に、画像の画素で指定する
  --json  結果を JSON で出す
`

const (
	strengthLongSide = 1280 // 線の太さは、画像の長辺をこの長さとみなして測る
	fullStroke       = 4    // これより太い線や塗りは、太さで差をつけない
	sameStrength     = 0.1  // 差が、強いほうのこの割合より小さければ同じ
	aroundItem       = 8
)

type rankItem struct {
	Name     string  `json:"name"`
	Box      box     `json:"box"`
	Strength float64 `json:"strength"`
}

// mismatch は、大事なほうが強く見えていない組。
type mismatch struct {
	Important string `json:"important"`
	Other     string `json:"other"`
	// "reversed" は other のほうが強い、"same" はほぼ同じ
	Kind string `json:"kind"`

	strengths [2]float64
}

type rankReport struct {
	Width      int        `json:"width"`
	Height     int        `json:"height"`
	Items      []rankItem `json:"items"`
	Mismatches []mismatch `json:"mismatches"`
}

func runRank(args []string, stdout io.Writer) error {
	var wanted namedBoxes
	flags := flag.NewFlagSet("gaze-it rank", flag.ContinueOnError)
	flags.Var(&wanted, "item", "")
	asJSON := flags.Bool("json", false, "")
	paths, err := parseAnywhere(flags, args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, rankUsage)
		return nil
	} else if err != nil {
		return fmt.Errorf("%w\n\n%s", err, rankUsage)
	}
	if len(paths) != 1 || len(wanted) < 2 {
		return fmt.Errorf("画像 1 枚と、--item を 2 つ以上指定してください\n\n%s", rankUsage)
	}

	picture, err := gaze.ReadPicture(paths[0])
	if err != nil {
		return fmt.Errorf("画像を読めません: %w", err)
	}
	width, height := picture.Rect.Dx(), picture.Rect.Dy()
	img := gaze.ShrinkCrisply(picture, width, height)
	result := rankReport{Width: width, Height: height}
	for _, w := range wanted {
		if w.name == "" || slices.ContainsFunc(result.Items, func(i rankItem) bool { return i.Name == w.name }) {
			return errors.New("--item には、ほかと違う名前が要ります。例: --item 見出し=80,120,240,32")
		}
		if _, err := w.within(width, height); err != nil {
			return err
		}
		strength, ok := strengthOf(img, w.box)
		if !ok {
			return fmt.Errorf("「%s」が画像全体を囲んでいるので、まわりと比べられません", w.name)
		}
		result.Items = append(result.Items, rankItem{w.name, w.box, strength})
	}
	result.Mismatches = findMismatches(result.Items)

	if *asJSON {
		for i := range result.Items {
			result.Items[i].Strength = math.Round(result.Items[i].Strength*10) / 10
		}
		return writeJSON(stdout, result)
	}
	fmt.Fprintf(stdout, "画像: %d×%d\n\n", width, height)
	for _, m := range result.Mismatches {
		if m.Kind == "same" {
			fmt.Fprintf(stdout, "「%s」と「%s」がほぼ同じ強さです(%.0f 対 %.0f)\n", m.Important, m.Other, m.strengths[0], m.strengths[1])
		} else {
			fmt.Fprintf(stdout, "「%s」が「%s」より強く出ています(%.0f 対 %.0f)\n", m.Other, m.Important, m.strengths[1], m.strengths[0])
		}
	}
	if len(result.Mismatches) == 0 {
		fmt.Fprintln(stdout, "決めた順と、見た目の強さの食い違いはありません")
	}
	return nil
}

// findMismatches は、大事な順に並んだ部品のすべての組を比べる。
func findMismatches(items []rankItem) []mismatch {
	found := []mismatch{}
	for i, important := range items {
		for _, other := range items[i+1:] {
			a, b := important.Strength, other.Strength
			kind := ""
			if stronger := math.Max(a, b); stronger == 0 || math.Abs(a-b)/stronger < sameStrength {
				kind = "same"
			} else if b > a {
				kind = "reversed"
			}
			if kind != "" {
				found = append(found, mismatch{important.Name, other.Name, kind, [2]float64{a, b}})
			}
		}
	}
	return found
}

// strengthOf は、まわりの色との違い × 線の太さ。塗りは太い線とみなす。まわりがなければ ok が false になる。
func strengthOf(m gaze.RGBImage, b box) (value float64, ok bool) {
	screen := image.Rect(0, 0, m.Width, m.Height)
	inside := image.Rect(int(b.X), int(b.Y), int(math.Ceil(b.X+b.Width)), int(math.Ceil(b.Y+b.Height))).Intersect(screen)
	window := inside.Inset(-aroundItem).Intersect(screen)
	if window == inside {
		return 0, false
	}
	around := mainColor(m, window, func(at int) bool { return !image.Pt(at%m.Width, at/m.Width).In(inside) })

	// 縁に 1 画素の余白をつけ、枠の端で切れた塗りにも輪郭を作る
	w, h := inside.Dx()+2, inside.Dy()+2
	ink := make([]float64, w*h)
	var most float64
	for y := range inside.Dy() {
		for x := range inside.Dx() {
			i := ((inside.Min.Y+y)*m.Width + inside.Min.X + x) * 3
			d := toLab(float64(m.Data[i]), float64(m.Data[i+1]), float64(m.Data[i+2])).distance(around)
			if d >= 3 {
				ink[(y+1)*w+x+1] = d
				most = math.Max(most, d)
			}
		}
	}
	if most == 0 {
		return 0, true
	}
	var dark []float64
	for _, d := range ink {
		if d > most/2 {
			dark = append(dark, d)
		}
	}
	contrast := upperQuartile(dark)
	var area, outline float64
	for i := range ink {
		ink[i] = math.Min(1, ink[i]/contrast)
		area += ink[i]
	}
	for y := range h - 1 {
		for x := range w - 1 {
			at := y*w + x
			outline += math.Hypot(ink[at+1]-ink[at], ink[at+w]-ink[at])
		}
	}
	stroke := 2 * area / outline * strengthLongSide / float64(max(m.Width, m.Height))
	return contrast * math.Min(1, stroke/fullStroke), true
}

func upperQuartile(values []float64) float64 {
	slices.Sort(values)
	at := 0.75 * float64(len(values)-1)
	low := int(at)
	high := min(low+1, len(values)-1)
	return values[low] + (values[high]-values[low])*(at-float64(low))
}
