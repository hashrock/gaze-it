// Package gaze は、画面のスクリーンショットから、見られやすい場所と目立つ場所を推定する。
package gaze

import "math"

// 見られやすさの計算は ../../web/src/saliency と同じ。変えるときは両方を変え、
// ../gaze-it/testdata/expected.json を web で `pnpm test -u` を実行して作り直す。

const (
	CellSize     = 16
	strokeEdge   = 24
	topLeftDecay = 1.308
)

// Plane は 1 マス 16 画素の格子。TypeScript 版の Float32Array と丸めをそろえる。
type Plane struct {
	Width, Height int
	Data          []float32
}

func newPlane(width, height int) Plane {
	return Plane{width, height, make([]float32, width*height)}
}

func (p Plane) max() float32 {
	var max float32
	for _, v := range p.Data {
		if v > max {
			max = v
		}
	}
	return max
}

// EstimateAttention は √文字らしさ × 左上の偏り。最大は 1。
func EstimateAttention(img RGBImage) Plane {
	text := smooth(strokeAlternation(img))
	out := newPlane(text.Width, text.Height)
	for i, v := range text.Data {
		x := (float64(i%out.Width) + 0.5) / float64(out.Width)
		y := (float64(i/out.Width) + 0.5) / float64(out.Height)
		out.Data[i] = float32(math.Sqrt(float64(v)) * math.Exp(-topLeftDecay*(x+y)))
	}
	if max := out.max(); max > 0 {
		for i := range out.Data {
			out.Data[i] = float32(float64(out.Data[i]) / float64(max))
		}
	}
	return out
}

// strokeAlternation は、横に見て明暗が入れ替わる回数。細い線が並ぶ文字で多い。
func strokeAlternation(img RGBImage) Plane {
	out := newPlane(img.Width/CellSize, img.Height/CellSize)
	for y := range img.Height {
		lastSign := 0
		for x := 1; x < img.Width; x++ {
			if x%CellSize == 0 {
				lastSign = 0
			}
			step := img.gray(x, y) - img.gray(x-1, y)
			if math.Abs(step) <= strokeEdge {
				continue
			}
			sign := 1
			if step < 0 {
				sign = -1
			}
			if lastSign == -sign {
				out.Data[y/CellSize*out.Width+x/CellSize]++
			}
			lastSign = sign
		}
	}
	return out
}

func smooth(p Plane) Plane {
	out := newPlane(p.Width, p.Height)
	for y := range p.Height {
		for x := range p.Width {
			var sum, weights float64
			for ny := max(0, y-1); ny <= min(p.Height-1, y+1); ny++ {
				for nx := max(0, x-1); nx <= min(p.Width-1, x+1); nx++ {
					weight := 1.0
					if nx == x {
						weight *= 2
					}
					if ny == y {
						weight *= 2
					}
					sum += weight * float64(p.Data[ny*p.Width+nx])
					weights += weight
				}
			}
			out.Data[y*p.Width+x] = float32(sum / weights)
		}
	}
	return out
}
