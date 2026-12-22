package main

import (
	"math"
	"sort"
)

const (
	reach           = 5.5
	clearlyStronger = 3
	maxPlaces       = 6
	weakestStop     = 0.3
)

// point と area は、画像の左上を (0, 0)、右下を (1, 1) とする位置。
type point struct{ x, y float64 }
type area struct{ left, top, right, bottom float64 }

type outlook struct {
	// 3 秒以内にゴールを見る人の割合。0〜1
	seenWithin3s float64
	// ゴールより先に目に入りそうな場所
	ahead []point
}

// goalOutlook は、ゴールに文字らしさがなく推定できないとき ok が false になる。
func goalOutlook(attention plane, goal area) (result outlook, ok bool) {
	goalShare := shareOf(attention, goal)
	if goalShare == 0 {
		return outlook{}, false
	}
	w, h := float64(attention.width), float64(attention.height)
	result.seenWithin3s = 1 - math.Exp(-reach*goalShare)
	for _, place := range strongestPlaces(attention, 0, maxPlaces) {
		x, y := math.Floor(place.x*w), math.Floor(place.y*h)
		around := area{(x - 1) / w, (y - 1) / h, (x + 2) / w, (y + 2) / h}
		if !around.overlaps(goal) && shareOf(attention, around) >= goalShare*clearlyStronger {
			result.ahead = append(result.ahead, place)
		}
	}
	return result, true
}

// visitOrder は、目で追う順番の一例。
func visitOrder(attention plane) []point {
	return strongestPlaces(attention, float64(attention.max())*weakestStop, maxPlaces)
}

func (a area) overlaps(b area) bool {
	return a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom
}

// shareOf は、範囲内の見られやすさが画面全体に占める割合。
func shareOf(p plane, a area) float64 {
	w, h := float64(p.width), float64(p.height)
	covered := func(cell int, from, to float64) float64 {
		return math.Max(0, math.Min(float64(cell)+1, to)-math.Max(float64(cell), from))
	}
	var inside, total float64
	for i, v := range p.data {
		total += float64(v)
		inside += float64(v) * covered(i%p.width, a.left*w, a.right*w) * covered(i/p.width, a.top*h, a.bottom*h)
	}
	if total == 0 {
		return 0
	}
	return inside / total
}

type peak struct {
	value float32
	x, y  float64
}

// strongestPlaces は、強い順に、互いに短辺の 1/6 より離れた場所を選ぶ。
func strongestPlaces(p plane, weakest float64, limit int) []point {
	peaks := findPeaks(p)
	sort.SliceStable(peaks, func(i, j int) bool { return peaks[i].value > peaks[j].value })
	spacing := float64(min(p.width, p.height)) / 6
	var chosen []peak
	for _, candidate := range peaks {
		if len(chosen) == limit || float64(candidate.value) < weakest {
			break
		}
		apart := true
		for _, c := range chosen {
			apart = apart && math.Hypot(c.x-candidate.x, c.y-candidate.y) > spacing
		}
		if apart {
			chosen = append(chosen, candidate)
		}
	}
	places := make([]point, len(chosen))
	for i, c := range chosen {
		places[i] = point{c.x / float64(p.width), c.y / float64(p.height)}
	}
	return places
}

// findPeaks は、同じ値でつながったマスを 1 つの領域とみなし、周囲により高い値がないものを山とする。
func findPeaks(p plane) []peak {
	visited := make([]bool, len(p.data))
	var peaks []peak
	for first, value := range p.data {
		if visited[first] || value == 0 {
			continue
		}
		visited[first] = true
		region := []int{first}
		surrounded := true
		var sumX, sumY float64
		for k := 0; k < len(region); k++ {
			x, y := region[k]%p.width, region[k]/p.width
			sumX += float64(x) + 0.5
			sumY += float64(y) + 0.5
			for ny := max(0, y-1); ny <= min(p.height-1, y+1); ny++ {
				for nx := max(0, x-1); nx <= min(p.width-1, x+1); nx++ {
					n := ny*p.width + nx
					if p.data[n] > value {
						surrounded = false
					}
					if p.data[n] == value && !visited[n] {
						visited[n] = true
						region = append(region, n)
					}
				}
			}
		}
		if surrounded {
			count := float64(len(region))
			peaks = append(peaks, peak{value, sumX / count, sumY / count})
		}
	}
	return peaks
}
