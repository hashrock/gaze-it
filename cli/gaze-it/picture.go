package main

import (
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
)

const analysisLongSide = 640

// rgbImage は、1 画素を RGB の 3 つの値(0〜255)で持つ。
type rgbImage struct {
	width, height int
	data          []uint8
}

// gray は、積ごとに float64 へ直す。積和をまとめる最適化を防ぎ、しきい値ちょうどの判定を TypeScript 版とそろえる。
func (m rgbImage) gray(x, y int) float64 {
	i := (y*m.width + x) * 3
	r, g, b := float64(m.data[i]), float64(m.data[i+1]), float64(m.data[i+2])
	return float64(float64(0.299*r)+float64(0.587*g)) + float64(0.114*b)
}

func readPicture(path string) (*image.RGBA, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	decoded, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}
	bounds := decoded.Bounds()
	picture := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(picture, picture.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(picture, picture.Bounds(), decoded, bounds.Min, draw.Over)
	return picture, nil
}

// toAnalysisImage は、長辺を 640 にそろえる。
func toAnalysisImage(src *image.RGBA) rgbImage {
	srcW, srcH := src.Rect.Dx(), src.Rect.Dy()
	scale := float64(analysisLongSide) / float64(max(srcW, srcH))
	fit := func(side int) int {
		return max(1, int(math.Floor(float64(side)*scale/cellSize+0.5))) * cellSize
	}
	width, height := fit(srcW), fit(srcH)
	return average(src, coverage(srcW, width), coverage(srcH, height))
}

// average は、縮小後の 1 画素ごとに、columns と rows が指す元の画素を平均する。
func average(src *image.RGBA, columns, rows [][]covered) rgbImage {
	width, height := len(columns), len(rows)
	out := rgbImage{width: width, height: height, data: make([]uint8, width*height*3)}
	for y, row := range rows {
		for x, column := range columns {
			var sum [3]float64
			var total float64
			for _, v := range row {
				for _, u := range column {
					weight := v.weight * u.weight
					i := src.PixOffset(u.index, v.index)
					for c := range 3 {
						sum[c] += weight * float64(src.Pix[i+c])
					}
					total += weight
				}
			}
			for c := range 3 {
				out.data[(y*out.width+x)*3+c] = uint8(sum[c]/total + 0.5)
			}
		}
	}
	return out
}

type covered struct {
	index  int
	weight float64
}

// coverage は、縮小後の 1 画素に重なる元の画素と、その重なりの長さ。
func coverage(from, to int) [][]covered {
	ratio := float64(from) / float64(to)
	out := make([][]covered, to)
	for i := range out {
		start, end := float64(i)*ratio, float64(i+1)*ratio
		for k := int(start); k < from && float64(k) < end; k++ {
			weight := math.Min(float64(k+1), end) - math.Max(float64(k), start)
			if weight > 1e-9 {
				out[i] = append(out[i], covered{k, weight})
			}
		}
	}
	return out
}

// wholePixels は、縮小後の 1 画素に中心が入る元の画素。隣と分け合わないので、文字の色がにじみにくい。
func wholePixels(from, to int) [][]covered {
	ratio := float64(from) / float64(to)
	out := make([][]covered, to)
	for i := range out {
		for k := int(float64(i)*ratio + 0.5); k < min(from, int(float64(i+1)*ratio+0.5)); k++ {
			out[i] = append(out[i], covered{k, 1})
		}
	}
	return out
}

var (
	heatColor  = color.RGBA{225, 40, 20, 255}
	goalColor  = color.RGBA{37, 99, 235, 255}
	aheadColor = color.RGBA{23, 23, 23, 255}
	halo       = color.RGBA{255, 255, 255, 255}
)

// writeOverlay は、見られやすさを赤、ゴールを青い枠、先に目に入りそうな場所を黒い丸で重ねる。
func writeOverlay(path string, picture *image.RGBA, attention plane, goals []area, ahead []point) error {
	out := clonePicture(picture)
	width, height := out.Rect.Dx(), out.Rect.Dy()
	for y := range height {
		for x := range width {
			fx, fy := (float64(x)+0.5)/float64(width), (float64(y)+0.5)/float64(height)
			blend(out, x, y, heatColor, 0.6*attention.sample(fx, fy))
		}
	}
	for _, g := range goals {
		paintFrame(out, g, goalColor)
	}
	radius := float64(max(width, height)) / 60
	for _, p := range ahead {
		x, y := int(p.x*float64(width)), int(p.y*float64(height))
		bounds := image.Rect(x, y, x+1, y+1).Inset(-int(radius) - 1)
		paintOutline(out, bounds, aheadColor, func(px, py float64) float64 {
			return math.Hypot(px-p.x*float64(width), py-p.y*float64(height)) - radius
		})
	}
	return writePNG(path, out)
}

func clonePicture(picture *image.RGBA) *image.RGBA {
	out := image.NewRGBA(picture.Rect)
	copy(out.Pix, picture.Pix)
	return out
}

func writePNG(path string, picture *image.RGBA) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(file, picture); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func paintFrame(out *image.RGBA, a area, c color.RGBA) {
	width, height := float64(out.Rect.Dx()), float64(out.Rect.Dy())
	bounds := image.Rect(int(a.left*width), int(a.top*height), int(a.right*width)+1, int(a.bottom*height)+1)
	paintOutline(out, bounds, c, func(x, y float64) float64 {
		return math.Max(math.Max(a.left*width-x, x-a.right*width), math.Max(a.top*height-y, y-a.bottom*height))
	})
}

// paintOutline は、形の外側へ、色、白の順に縁取る。outside は形からの距離で、内側は負。
func paintOutline(out *image.RGBA, bounds image.Rectangle, c color.RGBA, outside func(x, y float64) float64) {
	thick := math.Max(2, float64(max(out.Rect.Dx(), out.Rect.Dy()))/480)
	bounds = bounds.Inset(-int(thick*1.7) - 2).Intersect(out.Rect)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			switch distance := outside(float64(x), float64(y)); {
			case distance >= 0 && distance < thick:
				out.SetRGBA(x, y, c)
			case distance >= thick && distance < thick*1.7:
				out.SetRGBA(x, y, halo)
			}
		}
	}
}

func blend(out *image.RGBA, x, y int, c color.RGBA, alpha float64) {
	i := out.PixOffset(x, y)
	for k, v := range [3]uint8{c.R, c.G, c.B} {
		out.Pix[i+k] = uint8(float64(out.Pix[i+k])*(1-alpha) + float64(v)*alpha)
	}
}

// sample は、マスの間をなめらかに補う。
func (p plane) sample(fx, fy float64) float64 {
	x, y := fx*float64(p.width)-0.5, fy*float64(p.height)-0.5
	x0, y0 := math.Floor(x), math.Floor(y)
	at := func(cx, cy float64) float64 {
		ix := min(p.width-1, max(0, int(cx)))
		iy := min(p.height-1, max(0, int(cy)))
		return float64(p.data[iy*p.width+ix])
	}
	tx, ty := x-x0, y-y0
	return (at(x0, y0)*(1-tx)+at(x0+1, y0)*tx)*(1-ty) + (at(x0, y0+1)*(1-tx)+at(x0+1, y0+1)*tx)*ty
}
