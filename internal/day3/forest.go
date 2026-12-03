package day3

import "aoc_2026/internal/common"

type Forest struct {
	forest []string
}

func NewForest(input []byte) Forest {
	return Forest{
		forest: common.LineSeparatedData(input),
	}
}

func (f Forest) GetCoord(x, y int) byte {
	// Row major order - y then x
	return f.forest[y][x]
}

func (f Forest) GetCoordVec(v Vec2) byte {
	// Row major order - y then x
	return f.forest[v.Y][v.X]
}

func (f Forest) Width() int {
	return len(f.forest[0])
}

func (f Forest) Height() int {
	return len(f.forest)
}

func (f Forest) WithinBounds(x, y int) bool {
	return x < f.Width() &&
		y < f.Height() &&
		x >= 0 &&
		y >= 0
}

func (f Forest) WithinBoundsVec(v Vec2) bool {
	return v.X < f.Width() &&
		v.Y < f.Height() &&
		v.X >= 0 &&
		v.Y >= 0
}
