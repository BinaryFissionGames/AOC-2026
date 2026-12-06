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
