package main

import (
	"compress/gzip"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hashrock/gaze-it/cli/gaze"
)

type expectedPoint struct{ X, Y float64 }

func samePoints(t *testing.T, name string, got []gaze.Point, want []expectedPoint) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %d か所、期待は %d か所", name, len(got), len(want))
	}
	for i := range got {
		if math.Hypot(got[i].X-want[i].X, got[i].Y-want[i].Y) > 1e-9 {
			t.Errorf("%s[%d]: %v、期待は %v", name, i, got[i], want[i])
		}
	}
}

func samePlane(t *testing.T, name string, got gaze.Plane, want []float64) {
	t.Helper()
	if len(got.Data) != len(want) {
		t.Fatalf("%s: %d マス、期待は %d マス", name, len(got.Data), len(want))
	}
	for i, v := range got.Data {
		if math.Abs(float64(v)-want[i]) > 1e-5 {
			t.Fatalf("%s のマス %d: %v、期待は %v", name, i, v, want[i])
		}
	}
}

// 期待値は TypeScript 版が作る(web/test/cliAgreement.test.ts)。
func Testブラウザとおなじ結果を出す(t *testing.T) {
	file, err := os.Open("testdata/screen-640x400.rgb.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	unzipped, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	rgb, err := io.ReadAll(unzipped)
	if err != nil {
		t.Fatal(err)
	}
	var want struct {
		Attention  []float64
		Salience   []float64
		VisitOrder []expectedPoint
		Goals      []struct {
			Name    string
			Area    struct{ Left, Top, Right, Bottom float64 }
			Outlook *struct {
				SeenWithin3s float64
				Ahead        []expectedPoint
			}
		}
	}
	text, err := os.ReadFile("testdata/expected.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(text, &want); err != nil {
		t.Fatal(err)
	}

	img := gaze.RGBImage{Width: 640, Height: 400, Data: rgb}
	attention := gaze.EstimateAttention(img)
	samePlane(t, "見られやすさ", attention, want.Attention)
	samePlane(t, "目立ち方", gaze.EstimateSalience(img), want.Salience)
	samePoints(t, "visitOrder", gaze.VisitOrder(attention), want.VisitOrder)
	for _, g := range want.Goals {
		got, ok := gaze.GoalOutlook(attention, gaze.Area{Left: g.Area.Left, Top: g.Area.Top, Right: g.Area.Right, Bottom: g.Area.Bottom})
		if ok != (g.Outlook != nil) {
			t.Fatalf("%s: 推定できたか = %v", g.Name, ok)
		}
		if !ok {
			continue
		}
		if math.Abs(got.SeenWithin3s-g.Outlook.SeenWithin3s) > 1e-6 {
			t.Errorf("%s: %v、期待は %v", g.Name, got.SeenWithin3s, g.Outlook.SeenWithin3s)
		}
		samePoints(t, g.Name, got.Ahead, g.Outlook.Ahead)
	}
}

// 1280×800 の右下に、文字の代わりの縦線を置いた画像
func writeLines(t *testing.T) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 1280, 800))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	for x := 1000; x < 1160; x++ {
		for y := 640; y < 680; y++ {
			if x/4%2 == 0 {
				img.SetRGBA(x, y, color.RGBA{20, 20, 20, 255})
			}
		}
	}
	path := filepath.Join(t.TempDir(), "lines.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
	return path
}

func Test元の画像の画素でゴールを受け取り場所を返す(t *testing.T) {
	path := writeLines(t)
	overlay := filepath.Join(t.TempDir(), "overlay.png")
	var out strings.Builder
	if err := run([]string{path, "--json", "--goal", "線=1000,640,160,40", "--goal", "0,0,100,100", "--out", overlay}, &out); err != nil {
		t.Fatal(err)
	}
	var got report
	if err := json.Unmarshal([]byte(out.String()), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.VisitOrder) == 0 || got.VisitOrder[0].X < 980 || got.VisitOrder[0].X > 1180 || got.VisitOrder[0].Y < 620 || got.VisitOrder[0].Y > 700 {
		t.Errorf("線の場所を指していない: %v", got.VisitOrder)
	}
	if got.Goals[0].Name != "線" || got.Goals[0].SeenWithin3s == nil || *got.Goals[0].SeenWithin3s < 0.3 {
		t.Errorf("線が見られにくいと出た: %+v", got.Goals[0])
	}
	if got.Goals[1].SeenWithin3s != nil {
		t.Errorf("何もない場所を推定した: %v", *got.Goals[1].SeenWithin3s)
	}
	written, err := gaze.ReadPicture(overlay)
	if err != nil || written.Rect.Dx() != 1280 || written.Rect.Dy() != 800 {
		t.Errorf("重ねた画像が元と同じ大きさでない: %v", err)
	}
}

func Test間違った指定はエラーにする(t *testing.T) {
	path := writeLines(t)
	for _, args := range [][]string{
		{},
		{path, path},
		{"ない.png"},
		{path, "--goal", "保存=1,2,3"},
		{path, "--goal", "保存=1,2,0,4"},
		{path, "--goal", "画像の外=2000,100,50,50"},
		{"search", path},
		{"search", path, "--target", "画像の外=2000,100,50,50"},
		{"rank", path, "--item", "線=1000,640,160,40"},
		{"rank", path, "--item", "線=1000,640,160,40", "--item", "0,0,100,100"},
		{"rank", path, "--item", "線=1000,640,160,40", "--item", "線=0,0,100,100"},
		{"rank", path, "--item", "線=1000,640,160,40", "--item", "全体=0,0,1280,800"},
		{"budget", path},
		{"budget", path, "--region", "0,0,100,100"},
		{"budget", path, "--region", "画像の外=2000,100,50,50"},
	} {
		if err := run(args, io.Discard); err == nil {
			t.Errorf("エラーにならない: %q", args)
		}
	}
}

func Test同じ色の部品だけを数える(t *testing.T) {
	picture := image.NewRGBA(image.Rect(0, 0, 900, 600))
	fill := func(x, y, w, h int, c color.RGBA) {
		draw.Draw(picture, image.Rect(x, y, x+w, y+h), image.NewUniform(c), image.Point{}, draw.Src)
	}
	blue, black := color.RGBA{30, 80, 160, 255}, color.RGBA{0, 0, 0, 255}
	fill(0, 0, 900, 600, color.RGBA{255, 255, 255, 255})
	fill(100, 100, 80, 30, blue) // 目標
	fill(183, 100, 80, 30, blue) // 隣にくっついて並ぶ
	fill(600, 400, 80, 30, blue)
	fill(100, 300, 80, 30, black)
	fill(300, 300, 80, 30, black)
	for x := range 200 { // 写真のように色がなだらかに変わる
		fill(500+x, 50, 1, 150, color.RGBA{uint8(x), uint8(40 + x), uint8(100 + x/2), 255})
	}

	for _, c := range []struct {
		target gaze.Area
		want   []image.Point
	}{
		{gaze.Area{Left: 100. / 900, Top: 100. / 600, Right: 180. / 900, Bottom: 130. / 600}, []image.Point{{223, 115}, {640, 415}}},
		{gaze.Area{Left: 100. / 900, Top: 300. / 600, Right: 180. / 900, Bottom: 330. / 600}, []image.Point{{340, 315}}},
	} {
		found := newSearchScreen(picture).sameColorAs(c.target)
		for _, want := range c.want {
			if !slices.ContainsFunc(found, func(a gaze.Area) bool {
				return math.Hypot((a.Left+a.Right)*450-float64(want.X), (a.Top+a.Bottom)*300-float64(want.Y)) < 5
			}) {
				t.Errorf("%v の候補がない: %v", want, found)
			}
		}
		if len(found) != len(c.want) {
			t.Errorf("候補が %d 個、期待は %d 個: %v", len(found), len(c.want), found)
		}
	}
}

func Test同じ色がほかに多いほど目標は目立たない(t *testing.T) {
	picture := image.NewRGBA(image.Rect(0, 0, 900, 600))
	fill := func(x, y int, c color.RGBA) {
		draw.Draw(picture, image.Rect(x, y, x+80, y+30), image.NewUniform(c), image.Point{}, draw.Src)
	}
	draw.Draw(picture, picture.Rect, image.White, image.Point{}, draw.Src)
	target := gaze.Area{Left: 100. / 900, Top: 100. / 600, Right: 180. / 900, Bottom: 130. / 600}
	standout := func() float64 { return newSearchScreen(picture).standout(target) }
	blue := color.RGBA{30, 80, 160, 255}
	fill(100, 100, blue)
	alone := standout()
	fill(600, 400, color.RGBA{200, 30, 30, 255})
	withOtherColor := standout()
	fill(300, 300, blue)
	withSameColor := standout()
	if math.Abs(withOtherColor/alone-1) > 0.1 || withSameColor > alone*0.6 {
		t.Errorf("単独 %.1f、別の色を足す %.1f、同じ色を足す %.1f", alone, withOtherColor, withSameColor)
	}
}

func Test刺激を役割ごとに分け重なりは後の役割に入れる(t *testing.T) {
	salience := gaze.Plane{Width: 4, Height: 1, Data: make([]float32, 4)}
	copy(salience.Data, []float32{1, 1, 2, 4})
	roles, unassigned, ok := divideBudget(salience, []region{
		{"作品", gaze.Area{Left: 0, Top: 0, Right: 0.75, Bottom: 1}},
		{"操作", gaze.Area{Left: 0.5, Top: 0, Right: 0.75, Bottom: 1}},
		{"作品", gaze.Area{Left: 0.875, Top: 0, Right: 1, Bottom: 1}},
	})
	if !ok || len(roles) != 2 {
		t.Fatalf("役割が 2 つにまとまらない: %+v", roles)
	}
	if roles[0] != (rolePortion{"作品", portion{0.5, 0.625}}) || roles[1] != (rolePortion{"操作", portion{0.25, 0.25}}) || unassigned != (portion{0.25, 0.125}) {
		t.Errorf("内訳が違う: %+v 役割なし %+v", roles, unassigned)
	}
	if _, _, ok := divideBudget(gaze.Plane{Width: 4, Height: 1, Data: make([]float32, 4)}, nil); ok {
		t.Error("刺激のない画面で内訳を出した")
	}
}

func Test大事な順と強さの食い違う組をすべて挙げる(t *testing.T) {
	picture := image.NewRGBA(image.Rect(0, 0, 1280, 800))
	fill := func(x, y, w, h int, c color.Color) {
		draw.Draw(picture, image.Rect(x, y, x+w, y+h), image.NewUniform(c), image.Point{}, draw.Src)
	}
	fill(0, 0, 1280, 800, color.White)
	fill(110, 110, 100, 2, color.Black) // 太さ 2 の線は、満点の半分
	fill(110, 210, 100, 30, color.Black)
	fill(110, 310, 100, 40, color.Black)
	path := filepath.Join(t.TempDir(), "items.png")
	if err := gaze.WritePNG(path, picture); err != nil {
		t.Fatal(err)
	}
	line, button, bigger := "線=100,100,120,22", "ボタン=110,210,100,30", "大きいボタン=100,300,120,60"

	rank := func(items ...string) rankReport {
		args := []string{"rank", path, "--json"}
		for _, item := range items {
			args = append(args, "--item", item)
		}
		var out strings.Builder
		if err := run(args, &out); err != nil {
			t.Fatal(err)
		}
		var got rankReport
		if err := json.Unmarshal([]byte(out.String()), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	got := rank(line, button, bigger)
	for i, want := range []float64{50, 100, 100} {
		if math.Abs(got.Items[i].Strength-want) > 2 {
			t.Errorf("%s の強さが %.1f、期待は約 %.0f", got.Items[i].Name, got.Items[i].Strength, want)
		}
	}
	want := []mismatch{
		{Important: "線", Other: "ボタン", Kind: "reversed"},
		{Important: "線", Other: "大きいボタン", Kind: "reversed"},
		{Important: "ボタン", Other: "大きいボタン", Kind: "same"},
	}
	if !slices.Equal(got.Mismatches, want) {
		t.Errorf("食い違いが %+v、期待は %+v", got.Mismatches, want)
	}
	if got := rank(button, line); len(got.Mismatches) != 0 {
		t.Errorf("合っている順を食い違いとした: %+v", got.Mismatches)
	}
}
