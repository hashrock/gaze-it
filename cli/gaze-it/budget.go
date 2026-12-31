package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"slices"

	"github.com/hashrock/gaze-it/cli/gaze"
)

const budgetUsage = `使い方: gaze-it budget <画像> --region 役割=x,y,幅,高さ [--region ...] [--json]

  画面の刺激(まわりとの明るさ・色・向きの違い)が、どの役割に何 % あるかを出す。
  --region  役割を付ける場所。画像の画素で指定する。同じ役割を何度でも書ける。重なりは後のものが優先
  --json    結果を JSON で出す
`

type region struct {
	role string
	area gaze.Area
}

type portion struct {
	// 画面全体に占める割合。0〜1
	Share float64 `json:"share"`
	Area  float64 `json:"area"`
}

type rolePortion struct {
	Role string `json:"role"`
	portion
}

type budgetReport struct {
	Width      int           `json:"width"`
	Height     int           `json:"height"`
	Roles      []rolePortion `json:"roles"`
	Unassigned portion       `json:"unassigned"`
}

// divideBudget は、刺激と面積を役割ごとに合計する。刺激のない画面では ok が false になる。
func divideBudget(salience gaze.Plane, regions []region) (roles []rolePortion, unassigned portion, ok bool) {
	width, height := salience.Width*gaze.CellSize, salience.Height*gaze.CellSize
	owner := make([]int, width*height) // 0 は役割なし
	for _, r := range regions {
		index := slices.IndexFunc(roles, func(p rolePortion) bool { return p.Role == r.role })
		if index < 0 {
			index = len(roles)
			roles = append(roles, rolePortion{Role: r.role})
		}
		pixel := func(ratio float64, side int) int { return int(math.Round(ratio * float64(side))) }
		for y := pixel(r.area.Top, height); y < pixel(r.area.Bottom, height); y++ {
			for x := pixel(r.area.Left, width); x < pixel(r.area.Right, width); x++ {
				owner[y*width+x] = index + 1
			}
		}
	}

	portions := make([]portion, len(roles)+1)
	var total float64
	for i, o := range owner {
		v := float64(salience.Data[i/width/gaze.CellSize*salience.Width+i%width/gaze.CellSize])
		portions[o].Share += v
		portions[o].Area++
		total += v
	}
	if total == 0 {
		return nil, portion{}, false
	}
	for i := range portions {
		portions[i].Share /= total
		portions[i].Area /= float64(len(owner))
	}
	for i := range roles {
		roles[i].portion = portions[i+1]
	}
	return roles, portions[0], true
}

func runBudget(args []string, stdout io.Writer) error {
	var wanted namedBoxes
	flags := flag.NewFlagSet("gaze-it budget", flag.ContinueOnError)
	flags.Var(&wanted, "region", "")
	asJSON := flags.Bool("json", false, "")
	paths, err := parseAnywhere(flags, args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, budgetUsage)
		return nil
	} else if err != nil {
		return fmt.Errorf("%w\n\n%s", err, budgetUsage)
	}
	if len(paths) != 1 || len(wanted) == 0 {
		return fmt.Errorf("画像 1 枚と、--region を 1 つ以上指定してください\n\n%s", budgetUsage)
	}

	picture, err := gaze.ReadPicture(paths[0])
	if err != nil {
		return fmt.Errorf("画像を読めません: %w", err)
	}
	width, height := picture.Rect.Dx(), picture.Rect.Dy()
	var regions []region
	for _, w := range wanted {
		if w.name == "" {
			return errors.New("--region には役割の名前が要ります。例: --region 操作=32,1504,532,72")
		}
		a, err := w.within(width, height)
		if err != nil {
			return err
		}
		regions = append(regions, region{w.name, a})
	}
	roles, unassigned, ok := divideBudget(gaze.EstimateSalience(gaze.ToAnalysisImage(picture)), regions)
	if !ok {
		return errors.New("画面に刺激がないので、内訳を出せません")
	}

	if *asJSON {
		for i := range roles {
			roles[i].portion = roles[i].rounded()
		}
		return writeJSON(stdout, budgetReport{width, height, roles, unassigned.rounded()})
	}
	fmt.Fprintf(stdout, "画像: %d×%d\n画面の刺激の内訳(視線の割合ではない)\n\n", width, height)
	for _, r := range append(roles, rolePortion{"役割なし", unassigned}) {
		fmt.Fprintf(stdout, "%s: %.0f%%(面積 %.0f%%)\n", r.Role, r.Share*100, r.Area*100)
	}
	return nil
}

func (p portion) rounded() portion {
	return portion{math.Round(p.Share*1000) / 1000, math.Round(p.Area*1000) / 1000}
}

func writeJSON(w io.Writer, v any) error {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	return encoder.Encode(v)
}
