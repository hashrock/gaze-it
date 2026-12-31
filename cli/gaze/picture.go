package gaze

import (
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
)

const analysisLongSide = 640

// RGBImage は、1 画素を RGB の 3 つの値(0〜255)で持つ。
type RGBImage struct {
	Width, Height int
	Data          []uint8
}

// gray は、積ごとに float64 へ直す。積和をまとめる最適化を防ぎ、しきい値ちょうどの判定を TypeScript 版とそろえる。
func (m RGBImage) gray(x, y int) float64 {
	i := (y*m.Width + x) * 3
	r, g, b := float64(m.Data[i]), float64(m.Data[i+1]), float64(m.Data[i+2])
	return float64(float64(0.299*r)+float64(0.587*g)) + float64(0.114*b)
}

func ReadPicture(path string) (*image.RGBA, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return DecodePicture(file)
}

// DecodePicture は、透けた部分を白で埋める。
func DecodePicture(r io.Reader) (*image.RGBA, error) {
	decoded, _, err := image.Decode(r)
	if err != nil {
		return nil, err
	}
	bounds := decoded.Bounds()
	picture := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(picture, picture.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(picture, picture.Bounds(), decoded, bounds.Min, draw.Over)
	return picture, nil
}

// ToAnalysisImage は、長辺を 640 にそろえる。
func ToAnalysisImage(src *image.RGBA) RGBImage {
	srcW, srcH := src.Rect.Dx(), src.Rect.Dy()
	scale := float64(analysisLongSide) / float64(max(srcW, srcH))
	fit := func(side int) int {
		return max(1, int(math.Floor(float64(side)*scale/CellSize+0.5))) * CellSize
	}
	width, height := fit(srcW), fit(srcH)
	return average(src, coverage(srcW, width), coverage(srcH, height))
}

// ShrinkCrisply は、元の画素を隣と分け合わずに縮める。文字の色がにじみにくい。
func ShrinkCrisply(src *image.RGBA, width, height int) RGBImage {
	return average(src, wholePixels(src.Rect.Dx(), width), wholePixels(src.Rect.Dy(), height))
}

// average は、縮小後の 1 画素ごとに、columns と rows が指す元の画素を平均する。
func average(src *image.RGBA, columns, rows [][]covered) RGBImage {
	width, height := len(columns), len(rows)
	out := RGBImage{Width: width, Height: height, Data: make([]uint8, width*height*3)}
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
				out.Data[(y*out.Width+x)*3+c] = uint8(sum[c]/total + 0.5)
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
	HeatColor  = color.RGBA{225, 40, 20, 255}
	GoalColor  = color.RGBA{37, 99, 235, 255}
	aheadColor = color.RGBA{23, 23, 23, 255}
	halo       = color.RGBA{255, 255, 255, 255}
)

// Overlay は、heat を赤、ゴールを青い枠、先に目に入りそうな場所を黒い丸で重ねる。
func Overlay(picture *image.RGBA, heat Plane, opacity float64, goals []Area, ahead []Point) *image.RGBA {
	out := ClonePicture(picture)
	width, height := out.Rect.Dx(), out.Rect.Dy()
	for y := range height {
		for x := range width {
			fx, fy := (float64(x)+0.5)/float64(width), (float64(y)+0.5)/float64(height)
			blend(out, x, y, HeatColor, opacity*heat.sample(fx, fy))
		}
	}
	for _, g := range goals {
		PaintFrame(out, g, GoalColor)
	}
	radius := float64(max(width, height)) / 60
	for _, p := range ahead {
		x, y := int(p.X*float64(width)), int(p.Y*float64(height))
		bounds := image.Rect(x, y, x+1, y+1).Inset(-int(radius) - 1)
		paintOutline(out, bounds, aheadColor, func(px, py float64) float64 {
			return math.Hypot(px-p.X*float64(width), py-p.Y*float64(height)) - radius
		})
	}
	return out
}

func ClonePicture(picture *image.RGBA) *image.RGBA {
	out := image.NewRGBA(picture.Rect)
	copy(out.Pix, picture.Pix)
	return out
}

func WritePNG(path string, picture *image.RGBA) error {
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

func PaintFrame(out *image.RGBA, a Area, c color.RGBA) {
	width, height := float64(out.Rect.Dx()), float64(out.Rect.Dy())
	bounds := image.Rect(int(a.Left*width), int(a.Top*height), int(a.Right*width)+1, int(a.Bottom*height)+1)
	paintOutline(out, bounds, c, func(x, y float64) float64 {
		return math.Max(math.Max(a.Left*width-x, x-a.Right*width), math.Max(a.Top*height-y, y-a.Bottom*height))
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
func (p Plane) sample(fx, fy float64) float64 {
	x, y := fx*float64(p.Width)-0.5, fy*float64(p.Height)-0.5
	x0, y0 := math.Floor(x), math.Floor(y)
	at := func(cx, cy float64) float64 {
		ix := min(p.Width-1, max(0, int(cx)))
		iy := min(p.Height-1, max(0, int(cy)))
		return float64(p.Data[iy*p.Width+ix])
	}
	tx, ty := x-x0, y-y0
	return (at(x0, y0)*(1-tx)+at(x0+1, y0)*tx)*(1-ty) + (at(x0, y0+1)*(1-tx)+at(x0+1, y0+1)*tx)*ty
}
