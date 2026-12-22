// gaze-it は、画面のスクリーンショット 1 枚から、見てほしい場所が目に入りやすいかを推定する。
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

//go:embed SKILL.md
var skill string

const usage = `使い方: gaze-it <画像> [--goal 名前=x,y,幅,高さ]... [--json] [--out 重ねた画像.png]

  --goal   見てほしい場所。画像の画素で指定する。何度でも書ける。名前は省ける
  --json   結果を JSON で出す
  --out    見られやすさ・ゴール・先に目に入りそうな場所を重ねた PNG を書き出す
  --skill  エージェント向けの手順書を出す
`

type box struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type goal struct {
	name string
	box  box
}

type goals []goal

func (g *goals) String() string { return "" }

func (g *goals) Set(text string) error {
	name, numbers, named := strings.Cut(text, "=")
	if !named {
		name, numbers = fmt.Sprintf("ゴール%d", len(*g)+1), text
	}
	parts := strings.Split(numbers, ",")
	if len(parts) != 4 {
		return errors.New("x,y,幅,高さ の 4 つの数で指定してください")
	}
	var v [4]float64
	for i, part := range parts {
		n, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return fmt.Errorf("数ではありません: %q", part)
		}
		v[i] = n
	}
	if v[2] <= 0 || v[3] <= 0 {
		return errors.New("幅と高さは 0 より大きくしてください")
	}
	*g = append(*g, goal{name, box{v[0], v[1], v[2], v[3]}})
	return nil
}

// spot は画像の画素での位置。
type spot struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type goalReport struct {
	Name string `json:"name"`
	Box  box    `json:"box"`
	// 文字が見当たらず推定できないときは null
	SeenWithin3s *float64 `json:"seenWithin3s"`
	Ahead        []spot   `json:"ahead"`
}

type report struct {
	Width      int          `json:"width"`
	Height     int          `json:"height"`
	VisitOrder []spot       `json:"visitOrder"`
	Goals      []goalReport `json:"goals"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "gaze-it:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	var wanted goals
	flags := flag.NewFlagSet("gaze-it", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Var(&wanted, "goal", "")
	asJSON := flags.Bool("json", false, "")
	out := flags.String("out", "", "")
	showSkill := flags.Bool("skill", false, "")

	// 画像の後ろに書いたオプションも読む
	var paths []string
	for rest := args; ; {
		if err := flags.Parse(rest); errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usage)
			return nil
		} else if err != nil {
			return fmt.Errorf("%w\n\n%s", err, usage)
		}
		if flags.NArg() == 0 {
			break
		}
		paths = append(paths, flags.Arg(0))
		rest = flags.Args()[1:]
	}
	if *showSkill {
		fmt.Fprint(stdout, skill)
		return nil
	}
	if len(paths) != 1 {
		return fmt.Errorf("画像を 1 枚指定してください\n\n%s", usage)
	}

	picture, err := readPicture(paths[0])
	if err != nil {
		return fmt.Errorf("画像を読めません: %w", err)
	}
	width, height := picture.Rect.Dx(), picture.Rect.Dy()
	attention := estimateAttention(toAnalysisImage(picture))
	toSpots := func(places []point) []spot {
		spots := make([]spot, len(places))
		for i, p := range places {
			spots[i] = spot{int(p.x * float64(width)), int(p.y * float64(height))}
		}
		return spots
	}

	result := report{Width: width, Height: height, VisitOrder: toSpots(visitOrder(attention)), Goals: []goalReport{}}
	var areas []area
	var allAhead []point
	for _, g := range wanted {
		a := area{
			left:   math.Max(0, g.box.X/float64(width)),
			top:    math.Max(0, g.box.Y/float64(height)),
			right:  math.Min(1, (g.box.X+g.box.Width)/float64(width)),
			bottom: math.Min(1, (g.box.Y+g.box.Height)/float64(height)),
		}
		if a.left >= a.right || a.top >= a.bottom {
			return fmt.Errorf("「%s」が画像(%d×%d)の外にあります。画素の倍率(devicePixelRatio)を確かめてください", g.name, width, height)
		}
		entry := goalReport{Name: g.name, Box: g.box, Ahead: []spot{}}
		if found, ok := goalOutlook(attention, a); ok {
			seen := math.Round(found.seenWithin3s*100) / 100
			entry.SeenWithin3s = &seen
			entry.Ahead = toSpots(found.ahead)
			allAhead = append(allAhead, found.ahead...)
		}
		areas = append(areas, a)
		result.Goals = append(result.Goals, entry)
	}

	if *out != "" {
		if err := writeOverlay(*out, picture, attention, areas, allAhead); err != nil {
			return fmt.Errorf("画像を書き出せません: %w", err)
		}
	}
	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetEscapeHTML(false)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}
	printReport(stdout, result)
	return nil
}

func printReport(w io.Writer, r report) {
	fmt.Fprintf(w, "画像: %d×%d\n見られやすい順の一例: %s\n", r.Width, r.Height, joinSpots(r.VisitOrder))
	for _, g := range r.Goals {
		if g.SeenWithin3s == nil {
			fmt.Fprintf(w, "\n%s: 文字が見当たらないので、推定できません\n", g.Name)
			continue
		}
		people := "10% 未満"
		if *g.SeenWithin3s >= 0.1 {
			people = fmt.Sprintf("約 %.0f%%", math.Round(*g.SeenWithin3s*10)*10)
		}
		fmt.Fprintf(w, "\n%s: 3 秒以内に見る人は %s(seenWithin3s %.2f)\n", g.Name, people, *g.SeenWithin3s)
		if len(g.Ahead) > 0 {
			fmt.Fprintf(w, "  先に目に入りそうな場所: %s\n", joinSpots(g.Ahead))
		} else {
			fmt.Fprintln(w, "  先に目に入りそうな場所: はっきり言えるものはなし(差が小さい場所は挙げない)")
		}
	}
}

func joinSpots(spots []spot) string {
	if len(spots) == 0 {
		return "なし"
	}
	texts := make([]string, len(spots))
	for i, s := range spots {
		texts[i] = fmt.Sprintf("(%d, %d)", s.X, s.Y)
	}
	return strings.Join(texts, " ")
}
