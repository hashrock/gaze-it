package gaze

import "math"

// 目立ち方(Itti–Koch)の計算は ../../web/src/saliency/saliency.ts と同じ。`gaze-it budget` と Mac アプリで使う。

const (
	pyramidTop         = 8
	mapLevel           = 4
	negligibleContrast = 0.01
	gaborRadius        = 5
	gaborSize          = 2*gaborRadius + 1
)

var (
	centerLevels    = []int{2, 3, 4}
	surroundOffsets = []int{3, 4}
	gaborFilters    = newGaborFilters()
)

// EstimateSalience は、明るさ・色・線の向きがまわりと違う度合い。最大は 1。
func EstimateSalience(img RGBImage) Plane {
	intensity, redGreen, blueYellow := earlyFeatures(img)
	pyramid := gaussianPyramid(intensity)

	color := sumPlanes(centerSurround(gaussianPyramid(redGreen)), centerSurround(gaussianPyramid(blueYellow)))
	var orientations []Plane
	for _, filter := range gaborFilters {
		energy := make([]Plane, len(pyramid))
		for level := centerLevels[0]; level < len(pyramid); level++ {
			energy[level] = filter.energy(pyramid[level])
		}
		orientations = append(orientations, promoteUniquePeaks(centerSurround(energy), 0))
	}

	total := sumPlanes(
		promoteUniquePeaks(centerSurround(pyramid), 0),
		promoteUniquePeaks(color, 0),
		promoteUniquePeaks(sumPlanes(orientations...), 0),
	)
	if max := float64(total.max()); max > 0 {
		for i, v := range total.Data {
			total.Data[i] = float32(float64(v) / max)
		}
	}
	return total
}

func earlyFeatures(img RGBImage) (intensity, redGreen, blueYellow Plane) {
	intensity = newPlane(img.Width, img.Height)
	redGreen = newPlane(img.Width, img.Height)
	blueYellow = newPlane(img.Width, img.Height)
	channel := func(i, c int) float64 { return float64(img.Data[i*3+c]) }
	for i := range intensity.Data {
		intensity.Data[i] = float32((channel(i, 0) + channel(i, 1) + channel(i, 2)) / 765)
	}
	hueVisibleAbove := float64(intensity.max()) / 10
	for i, v := range intensity.Data {
		if float64(v) <= hueVisibleAbove {
			continue
		}
		sum := float64(v) * 765
		r, g, b := channel(i, 0)/sum, channel(i, 1)/sum, channel(i, 2)/sum
		red := math.Max(0, r-(g+b)/2)
		green := math.Max(0, g-(r+b)/2)
		blue := math.Max(0, b-(r+g)/2)
		yellow := math.Max(0, (r+g)/2-math.Abs(r-g)/2-b)
		redGreen.Data[i] = float32(red - green)
		blueYellow.Data[i] = float32(blue - yellow)
	}
	return intensity, redGreen, blueYellow
}

// centerSurround は、細かい階層と粗い階層の差を正規化し、全階層分を足し合わせる。
func centerSurround(pyramid []Plane) Plane {
	var contrasts []Plane
	for _, level := range centerLevels {
		center := pyramid[level]
		for _, offset := range surroundOffsets {
			surround := enlarge(pyramid[level+offset], 1<<offset, center.Width, center.Height)
			contrast := newPlane(center.Width, center.Height)
			for i, v := range center.Data {
				contrast.Data[i] = float32(math.Abs(float64(v) - float64(surround.Data[i])))
			}
			contrast = promoteUniquePeaks(contrast, negligibleContrast)
			for range mapLevel - level {
				contrast = halve(contrast)
			}
			contrasts = append(contrasts, contrast)
		}
	}
	return sumPlanes(contrasts...)
}

// promoteUniquePeaks は、突出した山が 1 つの地図を強め、似た山が並ぶ地図を弱める。
func promoteUniquePeaks(p Plane, negligible float64) Plane {
	out := newPlane(p.Width, p.Height)
	max := float64(p.max())
	if max <= negligible {
		return out
	}
	peaks := findPeaks(p)
	var meanOfOthers float64
	if others := float64(len(peaks) - 1); others > 0 {
		var sum float64
		for _, peak := range peaks {
			sum += float64(peak.value)
		}
		meanOfOthers = (sum/max - 1) / others
	}
	weight := (1 - meanOfOthers) * (1 - meanOfOthers)
	for i, v := range p.Data {
		out.Data[i] = float32(float64(v) / max * weight)
	}
	return out
}

func sumPlanes(planes ...Plane) Plane {
	out := newPlane(planes[0].Width, planes[0].Height)
	for _, p := range planes {
		for i, v := range p.Data {
			out.Data[i] += v
		}
	}
	return out
}

// clamped は、端の外を最も近い画素で延長する。
func (p Plane) clamped(x, y int) float64 {
	return float64(p.Data[min(p.Height-1, max(0, y))*p.Width+min(p.Width-1, max(0, x))])
}

func gaussianPyramid(base Plane) []Plane {
	levels := []Plane{base}
	for len(levels) <= pyramidTop {
		levels = append(levels, halve(levels[len(levels)-1]))
	}
	return levels
}

func halve(p Plane) Plane {
	kernel := [4]float64{1. / 8, 3. / 8, 3. / 8, 1. / 8}
	narrow := newPlane((p.Width+1)/2, p.Height)
	for y := range narrow.Height {
		for x := range narrow.Width {
			var sum float64
			for k, weight := range kernel {
				sum += float64(weight * p.clamped(2*x-1+k, y))
			}
			narrow.Data[y*narrow.Width+x] = float32(sum)
		}
	}
	out := newPlane(narrow.Width, (p.Height+1)/2)
	for y := range out.Height {
		for x := range out.Width {
			var sum float64
			for k, weight := range kernel {
				sum += float64(weight * narrow.clamped(x, 2*y-1+k))
			}
			out.Data[y*out.Width+x] = float32(sum)
		}
	}
	return out
}

func enlarge(p Plane, factor, width, height int) Plane {
	out := newPlane(width, height)
	for y := range height {
		sy := (float64(y)+0.5)/float64(factor) - 0.5
		y0 := int(math.Floor(sy))
		fy := sy - float64(y0)
		for x := range width {
			sx := (float64(x)+0.5)/float64(factor) - 0.5
			x0 := int(math.Floor(sx))
			fx := sx - float64(x0)
			top := float64(p.clamped(x0, y0)*(1-fx)) + float64(p.clamped(x0+1, y0)*fx)
			bottom := float64(p.clamped(x0, y0+1)*(1-fx)) + float64(p.clamped(x0+1, y0+1)*fx)
			out.Data[y*width+x] = float32(float64(top*(1-fy)) + float64(bottom*fy))
		}
	}
	return out
}

// gabor は、ある向きの線に反応するフィルター。
type gabor struct {
	even, odd [gaborSize * gaborSize]float32
}

func newGaborFilters() []gabor {
	const sigma, wavelength = 2, 5
	var filters []gabor
	for _, degrees := range []float64{0, 45, 90, 135} {
		angle := degrees * math.Pi / 180
		var f gabor
		var envelope [gaborSize * gaborSize]float32
		var total, evenSum float64
		for i := range envelope {
			x, y := float64(i%gaborSize-gaborRadius), float64(i/gaborSize-gaborRadius)
			phase := 2 * math.Pi * (float64(x*math.Cos(angle)) + float64(y*math.Sin(angle))) / wavelength
			envelope[i] = float32(math.Exp(-(x*x + y*y) / (2 * sigma * sigma)))
			f.even[i] = float32(float64(envelope[i]) * math.Cos(phase))
			f.odd[i] = float32(float64(envelope[i]) * math.Sin(phase))
			total += float64(envelope[i])
			evenSum += float64(f.even[i])
		}
		// 一様な明るさに反応しないよう直流成分を除く
		dc := evenSum / total
		for i := range envelope {
			f.even[i] = float32((float64(f.even[i]) - float64(dc*float64(envelope[i]))) / total)
			f.odd[i] = float32(float64(f.odd[i]) / total)
		}
		filters = append(filters, f)
	}
	return filters
}

func (f gabor) energy(p Plane) Plane {
	out := newPlane(p.Width, p.Height)
	for y := range p.Height {
		for x := range p.Width {
			var even, odd float64
			for i := range f.even {
				v := p.clamped(x+i%gaborSize-gaborRadius, y+i/gaborSize-gaborRadius)
				even += float64(float64(f.even[i]) * v)
				odd += float64(float64(f.odd[i]) * v)
			}
			out.Data[y*p.Width+x] = float32(math.Hypot(even, odd))
		}
	}
	return out
}
