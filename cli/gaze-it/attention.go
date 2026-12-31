package main

import "math"

// 見られやすさの計算は ../../web/src/saliency と同じ。変えるときは両方を変え、
// testdata/expected.json を web で `pnpm test -u` を実行して作り直す。

const (
	cellSize     = 16
	strokeEdge   = 24
	topLeftDecay = 1.308
)

// plane は 1 マス 16 画素の格子。TypeScript 版の Float32Array と丸めをそろえる。
type plane struct {
	width, height int
	data          []float32
}

func newPlane(width, height int) plane {
	return plane{width, height, make([]float32, width*height)}
}

func (p plane) max() float32 {
	var max float32
	for _, v := range p.data {
		if v > max {
			max = v
		}
	}
	return max
}

// estimateAttention は √文字らしさ × 左上の偏り。最大は 1。
func estimateAttention(img rgbImage) plane {
	text := smooth(strokeAlternation(img))
	out := newPlane(text.width, text.height)
	for i, v := range text.data {
		x := (float64(i%out.width) + 0.5) / float64(out.width)
		y := (float64(i/out.width) + 0.5) / float64(out.height)
		out.data[i] = float32(math.Sqrt(float64(v)) * math.Exp(-topLeftDecay*(x+y)))
	}
	if max := out.max(); max > 0 {
		for i := range out.data {
			out.data[i] = float32(float64(out.data[i]) / float64(max))
		}
	}
	return out
}

// strokeAlternation は、横に見て明暗が入れ替わる回数。細い線が並ぶ文字で多い。
func strokeAlternation(img rgbImage) plane {
	out := newPlane(img.width/cellSize, img.height/cellSize)
	for y := range img.height {
		lastSign := 0
		for x := 1; x < img.width; x++ {
			if x%cellSize == 0 {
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
				out.data[y/cellSize*out.width+x/cellSize]++
			}
			lastSign = sign
		}
	}
	return out
}

func smooth(p plane) plane {
	out := newPlane(p.width, p.height)
	for y := range p.height {
		for x := range p.width {
			var sum, weights float64
			for ny := max(0, y-1); ny <= min(p.height-1, y+1); ny++ {
				for nx := max(0, x-1); nx <= min(p.width-1, x+1); nx++ {
					weight := 1.0
					if nx == x {
						weight *= 2
					}
					if ny == y {
						weight *= 2
					}
					sum += weight * float64(p.data[ny*p.width+nx])
					weights += weight
				}
			}
			out.data[y*p.width+x] = float32(sum / weights)
		}
	}
	return out
}
