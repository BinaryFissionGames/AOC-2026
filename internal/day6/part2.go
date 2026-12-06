package day6

import (
	"fmt"
	"maps"
	"math"
	"slices"
)

func Part2(input []byte) (string, error) {
	conns, err := parseConnections(input)
	if err != nil {
		return "", fmt.Errorf("parse connections: %s", err)
	}

	corners := conns.findCorners()
	orientedCorners := conns.orientCorners(corners)

	width := int64(math.Sqrt(float64(len(conns))))
	grid := NewGrid(width)

	offset := int64(0)
	for {
		e1, e2 := conns.findEdges(orientedCorners[0])
		if e1[len(e1)-1] != corners[1] {
			e1, e2 = e2, e1
		}

		// Top Left -> top right edge
		grid.AddHorizontalEdge(offset, offset, e1)
		// Top Left -> bottom left edge
		grid.AddVerticalEdge(offset, offset, e2)

		// Now from the opposite corner
		e1, e2 = conns.findEdges(orientedCorners[3])
		if e1[len(e1)-1] != corners[2] {
			e1, e2 = e2, e1
		}

		slices.Reverse(e1)
		slices.Reverse(e2)

		// Top Left -> top right edge
		grid.AddHorizontalEdge(offset, width-offset-1, e1)
		// Top Left -> bottom left edge
		grid.AddVerticalEdge(width-offset-1, offset, e2)

		// Set up parameters for next layer of construction
		for i, c := range orientedCorners {
			orientedCorners[i] = nextCorner(conns, c)
		}

		conns.Skin()
		offset += 1
		if offset >= width/2 {
			// add center
			last := takeOneKey(conns)
			grid.Set(offset, offset, last)
			break
		}

	}

	// Grid is constructed

	// grid.Print()

	ops := []func(g Grid) Grid{
		Ident,
		FlippedX,
		FlippedY,
		FlippedXY,
	}

	g := grid

	for range 4 {
		for _, op := range ops {
			gTransformed := op(g)

			// gTransformed.Print()
			// fmt.Println("")

			if x, y, ok := GridGood(gTransformed); ok {
				return fmt.Sprintf("2026 at: %d,%d", x, y), nil
			}
		}

		g = Rotated(g)
	}

	// fmt.Printf("1: %d, %d\n", x1, y1)
	// fmt.Printf("2: %d, %d\n", x2, y2)
	// fmt.Printf("3: %d, %d\n", x3, y3)
	// fmt.Printf("2026: %d, %d\n", x4, y4)

	return "", fmt.Errorf("Could not find any solution")
}

// Find next corner by taking instersection of two adjacent edge pieces connections.
func nextCorner(conns ConnectionMap, corner int64) int64 {
	adj := slices.Collect(maps.Keys(conns[corner]))

	connAdjA := conns[adj[0]]
	connAdjB := conns[adj[1]]

	for k := range connAdjA {
		if k == corner {
			continue
		}

		if _, ok := connAdjB[k]; ok {
			return k
		}
	}

	// BAD
	return 0
}

func GridGood(g Grid) (v1, v2 int64, ok bool) {
	x1, y1 := g.GetCoord(1)
	x2, y2 := g.GetCoord(2)
	x3, y3 := g.GetCoord(3)
	x4, y4 := g.GetCoord(2026)

	t1, t2 := 47-x1, 30-y1

	if x2+t1 != 29 || y2+t2 != 59 {
		return 0, 0, false
	}

	if x3+t1 != 56 || y3+t2 != 35 {
		return 0, 0, false
	}

	return x4 + t1, y4 + t2, true
}
