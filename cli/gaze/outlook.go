package gaze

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

// Point と area は、画像の左上を (0, 0)、右下を (1, 1) とする位置。
type Point struct{ X, Y float64 }
type Area struct{ Left, Top, Right, Bottom float64 }

type Outlook struct {
	// 3 秒以内にゴールを見る人の割合。0〜1
	SeenWithin3s float64
	// ゴールより先に目に入りそうな場所
	Ahead []Point
}

// GoalOutlook は、ゴールに文字らしさがなく推定できないとき ok が false になる。
func GoalOutlook(attention Plane, goal Area) (result Outlook, ok bool) {
	goalShare := shareOf(attention, goal)
	if goalShare == 0 {
		return Outlook{}, false
	}
	w, h := float64(attention.Width), float64(attention.Height)
	result.SeenWithin3s = 1 - math.Exp(-reach*goalShare)
	for _, place := range strongestPlaces(attention, 0, maxPlaces) {
		x, y := math.Floor(place.X*w), math.Floor(place.Y*h)
		around := Area{(x - 1) / w, (y - 1) / h, (x + 2) / w, (y + 2) / h}
		if !around.overlaps(goal) && shareOf(attention, around) >= goalShare*clearlyStronger {
			result.Ahead = append(result.Ahead, place)
		}
	}
	return result, true
}

// VisitOrder は、目で追う順番の一例。
func VisitOrder(attention Plane) []Point {
	return strongestPlaces(attention, float64(attention.max())*weakestStop, maxPlaces)
}

func (a Area) overlaps(b Area) bool {
	return a.Left < b.Right && b.Left < a.Right && a.Top < b.Bottom && b.Top < a.Bottom
}

// shareOf は、範囲内の見られやすさが画面全体に占める割合。
func shareOf(p Plane, a Area) float64 {
	w, h := float64(p.Width), float64(p.Height)
	covered := func(cell int, from, to float64) float64 {
		return math.Max(0, math.Min(float64(cell)+1, to)-math.Max(float64(cell), from))
	}
	var inside, total float64
	for i, v := range p.Data {
		total += float64(v)
		inside += float64(v) * covered(i%p.Width, a.Left*w, a.Right*w) * covered(i/p.Width, a.Top*h, a.Bottom*h)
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
func strongestPlaces(p Plane, weakest float64, limit int) []Point {
	peaks := findPeaks(p)
	sort.SliceStable(peaks, func(i, j int) bool { return peaks[i].value > peaks[j].value })
	spacing := float64(min(p.Width, p.Height)) / 6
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
	places := make([]Point, len(chosen))
	for i, c := range chosen {
		places[i] = Point{c.x / float64(p.Width), c.y / float64(p.Height)}
	}
	return places
}

// findPeaks は、同じ値でつながったマスを 1 つの領域とみなし、周囲により高い値がないものを山とする。
func findPeaks(p Plane) []peak {
	visited := make([]bool, len(p.Data))
	var peaks []peak
	for first, value := range p.Data {
		if visited[first] || value == 0 {
			continue
		}
		visited[first] = true
		region := []int{first}
		surrounded := true
		var sumX, sumY float64
		for k := 0; k < len(region); k++ {
			x, y := region[k]%p.Width, region[k]/p.Width
			sumX += float64(x) + 0.5
			sumY += float64(y) + 0.5
			for ny := max(0, y-1); ny <= min(p.Height-1, y+1); ny++ {
				for nx := max(0, x-1); nx <= min(p.Width-1, x+1); nx++ {
					n := ny*p.Width + nx
					if p.Data[n] > value {
						surrounded = false
					}
					if p.Data[n] == value && !visited[n] {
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
