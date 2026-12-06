package day6

import "fmt"

type Grid struct {
	width int64
	arr   []int64
}

func NewGrid(width int64) Grid {
	return Grid{
		width: width,
		arr:   make([]int64, width*width),
	}
}

func (g Grid) Set(x, y, val int64) {
	g.arr[y*g.width+x] = val
}

func (g Grid) Get(x, y int64) int64 {
	return g.arr[y*g.width+x]
}

func (g Grid) AddHorizontalEdge(xOffset, yOffset int64, edge []int64) {
	for i, e := range edge {
		g.Set(xOffset+int64(i), yOffset, e)
	}
}

func (g Grid) AddVerticalEdge(xOffset, yOffset int64, edge []int64) {
	for i, e := range edge {
		g.Set(xOffset, yOffset+int64(i), e)
	}
}

func (g Grid) Print() {
	for x := 0; x < int(g.width); x++ {
		for y := 0; y < int(g.width); y++ {
			fmt.Printf("%4d ", g.Get(int64(x), int64(y)))
		}
		fmt.Print("\n")
	}
}

func (g Grid) GetCoord(val int64) (x, y int64) {
	for i, v := range g.arr {
		if v == val {
			return int64(i) % g.width, int64(i) / g.width
		}
	}

	return -1, -1
}

func FlippedX(g Grid) Grid {
	g2 := NewGrid(g.width)
	for x := int64(0); x < g.width; x++ {
		for y := int64(0); y < g.width; y++ {
			g2.Set(g.width-x-1, y, g.Get(x, y))
		}
	}

	return g2
}

func FlippedY(g Grid) Grid {
	g2 := NewGrid(g.width)
	for x := int64(0); x < g.width; x++ {
		for y := int64(0); y < g.width; y++ {
			g2.Set(x, g.width-y-1, g.Get(x, y))
		}
	}

	return g2
}

func FlippedXY(g Grid) Grid {
	g2 := NewGrid(g.width)
	for x := int64(0); x < g.width; x++ {
		for y := int64(0); y < g.width; y++ {
			g2.Set(g.width-x-1, g.width-y-1, g.Get(x, y))
		}
	}

	return g2
}

func Ident(g Grid) Grid {
	return g
}

func Rotated(g Grid) Grid {
	g2 := NewGrid(g.width)
	for x := int64(0); x < g.width; x++ {
		for y := int64(0); y < g.width; y++ {
			g2.Set(y, x, g.Get(x, y))
		}
	}

	return g2
}
