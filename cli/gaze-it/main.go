// gaze-it は、画面のスクリーンショット 1 枚から、見てほしい場所が目に入りやすいかを推定する。
package main

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/hashrock/gaze-it/cli/gaze"
)

//go:embed SKILL.md
var skill string

const usage = `使い方: gaze-it <画像> [--goal 名前=x,y,幅,高さ]... [--json] [--out 重ねた画像.png]
        gaze-it budget <画像> --region 役割=x,y,幅,高さ...   画面の刺激の内訳(詳しくは gaze-it budget -h)
        gaze-it search <画像> --target 名前=x,y,幅,高さ...   同じ色の紛らわしい候補(詳しくは gaze-it search -h)
        gaze-it rank <画像> --item 名前=x,y,幅,高さ...       大事な順と見た目の強さの食い違い(詳しくは gaze-it rank -h)

  --goal   見てほしい場所。画像の画素で指定する。何度でも書ける。名前は省ける
  --json   結果を JSON で出す
  --out    見られやすさ・ゴール・先に目に入りそうな場所を重ねた PNG を書き出す
  --skill  エージェント向けの手順書を出す
`

// overlayOpacity は、--out で重ねる見られやすさの濃さ。
const overlayOpacity = 0.6

type box struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// namedBox は「名前=x,y,幅,高さ」。名前がなければ空。
type namedBox struct {
	name string
	box  box
}

type namedBoxes []namedBox

func (n *namedBoxes) String() string { return "" }

func (n *namedBoxes) Set(text string) error {
	name, numbers, named := strings.Cut(text, "=")
	if !named {
		name, numbers = "", text
	}
	parts := strings.Split(numbers, ",")
	if len(parts) != 4 {
		return errors.New("x,y,幅,高さ の 4 つの数で指定してください")
	}
	var v [4]float64
	for i, part := range parts {
		number, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			return fmt.Errorf("数ではありません: %q", part)
		}
		v[i] = number
	}
	if v[2] <= 0 || v[3] <= 0 {
		return errors.New("幅と高さは 0 より大きくしてください")
	}
	*n = append(*n, namedBox{name, box{v[0], v[1], v[2], v[3]}})
	return nil
}

// within は、画像からはみ出た分を切り落とす。
func (n namedBox) within(width, height int) (gaze.Area, error) {
	a := gaze.Area{
		Left:   math.Max(0, n.box.X/float64(width)),
		Top:    math.Max(0, n.box.Y/float64(height)),
		Right:  math.Min(1, (n.box.X+n.box.Width)/float64(width)),
		Bottom: math.Min(1, (n.box.Y+n.box.Height)/float64(height)),
	}
	if a.Left >= a.Right || a.Top >= a.Bottom {
		return gaze.Area{}, fmt.Errorf("「%s」が画像(%d×%d)の外にあります。画素の倍率(devicePixelRatio)を確かめてください", n.name, width, height)
	}
	return a, nil
}

// parseAnywhere は、画像の後ろに書いたオプションも読む。
func parseAnywhere(flags *flag.FlagSet, args []string) (paths []string, err error) {
	flags.SetOutput(io.Discard)
	for rest := args; ; rest = flags.Args()[1:] {
		if err := flags.Parse(rest); err != nil {
			return nil, err
		}
		if flags.NArg() == 0 {
			return paths, nil
		}
		paths = append(paths, flags.Arg(0))
	}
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
	if len(args) > 0 {
		switch args[0] {
		case "budget":
			return runBudget(args[1:], stdout)
		case "search":
			return runSearch(args[1:], stdout)
		case "rank":
			return runRank(args[1:], stdout)
		}
	}
	var wanted namedBoxes
	flags := flag.NewFlagSet("gaze-it", flag.ContinueOnError)
	flags.Var(&wanted, "goal", "")
	asJSON := flags.Bool("json", false, "")
	out := flags.String("out", "", "")
	showSkill := flags.Bool("skill", false, "")

	paths, err := parseAnywhere(flags, args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, usage)
		return nil
	} else if err != nil {
		return fmt.Errorf("%w\n\n%s", err, usage)
	}
	if *showSkill {
		fmt.Fprint(stdout, skill)
		return nil
	}
	if len(paths) != 1 {
		return fmt.Errorf("画像を 1 枚指定してください\n\n%s", usage)
	}

	picture, err := gaze.ReadPicture(paths[0])
	if err != nil {
		return fmt.Errorf("画像を読めません: %w", err)
	}
	width, height := picture.Rect.Dx(), picture.Rect.Dy()
	attention := gaze.EstimateAttention(gaze.ToAnalysisImage(picture))
	toSpots := func(places []gaze.Point) []spot {
		spots := make([]spot, len(places))
		for i, p := range places {
			spots[i] = spot{int(p.X * float64(width)), int(p.Y * float64(height))}
		}
		return spots
	}

	result := report{Width: width, Height: height, VisitOrder: toSpots(gaze.VisitOrder(attention)), Goals: []goalReport{}}
	var areas []gaze.Area
	var allAhead []gaze.Point
	for i, g := range wanted {
		if g.name == "" {
			g.name = fmt.Sprintf("ゴール%d", i+1)
		}
		a, err := g.within(width, height)
		if err != nil {
			return err
		}
		entry := goalReport{Name: g.name, Box: g.box, Ahead: []spot{}}
		if found, ok := gaze.GoalOutlook(attention, a); ok {
			seen := math.Round(found.SeenWithin3s*100) / 100
			entry.SeenWithin3s = &seen
			entry.Ahead = toSpots(found.Ahead)
			allAhead = append(allAhead, found.Ahead...)
		}
		areas = append(areas, a)
		result.Goals = append(result.Goals, entry)
	}

	if *out != "" {
		if err := gaze.WritePNG(*out, gaze.Overlay(picture, attention, overlayOpacity, areas, allAhead)); err != nil {
			return fmt.Errorf("画像を書き出せません: %w", err)
		}
	}
	if *asJSON {
		return writeJSON(stdout, result)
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
