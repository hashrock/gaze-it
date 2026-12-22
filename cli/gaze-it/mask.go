package main

import "image"

// mask は、画素ごとの真偽。
type mask struct {
	width, height int
	data          []bool
}

type maskRegion struct {
	bounds image.Rectangle
	count  int
}

func newMask(width, height int) mask { return mask{width, height, make([]bool, width*height)} }

// label は、上下左右につながった画素に 1 からの番号を付ける。番号 n の領域は regions[n-1]。
func (m mask) label() (labels []int, regions []maskRegion) {
	labels = make([]int, len(m.data))
	for first, on := range m.data {
		if !on || labels[first] != 0 {
			continue
		}
		number := len(regions) + 1
		labels[first] = number
		stack := []int{first}
		var region maskRegion
		for len(stack) > 0 {
			at := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			x, y := at%m.width, at/m.width
			region.bounds = region.bounds.Union(image.Rect(x, y, x+1, y+1))
			region.count++
			visit := func(next int) {
				if m.data[next] && labels[next] == 0 {
					labels[next] = number
					stack = append(stack, next)
				}
			}
			if x > 0 {
				visit(at - 1)
			}
			if x < m.width-1 {
				visit(at + 1)
			}
			if y > 0 {
				visit(at - m.width)
			}
			if y < m.height-1 {
				visit(at + m.width)
			}
		}
		regions = append(regions, region)
	}
	return labels, regions
}

// fillHoles は、縁とつながっていない空きを埋める。
func (m mask) fillHoles() mask {
	empty := newMask(m.width, m.height)
	for i, on := range m.data {
		empty.data[i] = !on
	}
	labels, regions := empty.label()
	filled := newMask(m.width, m.height)
	for i, number := range labels {
		filled.data[i] = number == 0 || !touchesEdge(regions[number-1].bounds, m.width, m.height)
	}
	return filled
}

func touchesEdge(b image.Rectangle, width, height int) bool {
	return b.Min.X == 0 || b.Min.Y == 0 || b.Max.X == width || b.Max.Y == height
}

// spread は、from から to までの隣に wanted があれば wanted にする。stride は 1 で横、幅で縦。外は false とみなす。
func (m mask) spread(wanted bool, from, to, stride int) mask {
	out := newMask(m.width, m.height)
	for at := range m.data {
		position, length := at%m.width, m.width
		if stride != 1 {
			position, length = at/m.width, m.height
		}
		found := false
		for offset := from; offset <= to && !found; offset++ {
			value := position+offset >= 0 && position+offset < length && m.data[at+offset*stride]
			found = value == wanted
		}
		out.data[at] = found == wanted
	}
	return out
}
