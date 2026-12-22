package main

import (
	"compress/gzip"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type expectedPoint struct{ X, Y float64 }

func samePoints(t *testing.T, name string, got []point, want []expectedPoint) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %d か所、期待は %d か所", name, len(got), len(want))
	}
	for i := range got {
		if math.Hypot(got[i].x-want[i].X, got[i].y-want[i].Y) > 1e-9 {
			t.Errorf("%s[%d]: %v、期待は %v", name, i, got[i], want[i])
		}
	}
}

// 期待値は TypeScript 版が作る(test/cliAgreement.test.ts)。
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

	attention := estimateAttention(rgbImage{640, 400, rgb})
	if len(attention.data) != len(want.Attention) {
		t.Fatalf("マスの数が違う: %d", len(attention.data))
	}
	for i, v := range attention.data {
		if math.Abs(float64(v)-want.Attention[i]) > 1e-5 {
			t.Fatalf("マス %d: %v、期待は %v", i, v, want.Attention[i])
		}
	}
	samePoints(t, "visitOrder", visitOrder(attention), want.VisitOrder)
	for _, g := range want.Goals {
		got, ok := goalOutlook(attention, area{g.Area.Left, g.Area.Top, g.Area.Right, g.Area.Bottom})
		if ok != (g.Outlook != nil) {
			t.Fatalf("%s: 推定できたか = %v", g.Name, ok)
		}
		if !ok {
			continue
		}
		if math.Abs(got.seenWithin3s-g.Outlook.SeenWithin3s) > 1e-6 {
			t.Errorf("%s: %v、期待は %v", g.Name, got.seenWithin3s, g.Outlook.SeenWithin3s)
		}
		samePoints(t, g.Name, got.ahead, g.Outlook.Ahead)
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
	written, err := readPicture(overlay)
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
	} {
		if err := run(args, io.Discard); err == nil {
			t.Errorf("エラーにならない: %q", args)
		}
	}
}
