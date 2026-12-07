package day6

import (
	"fmt"
	"maps"
	"math"
	"slices"
)

func Part2(input []byte) (string, error) {
	coords := []coord{
		{id: 1, x: 47, y: 30},
		{id: 2, x: 29, y: 59},
		{id: 3, x: 56, y: 35},
	}

	x, y, err := part2Parameterized(input, coords, 2026)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("2026 @ %d,%d", x, y), nil
}

type coord struct {
	id int64
	x  int64
	y  int64
}

func part2Parameterized(input []byte, coords []coord, target int64) (int64, int64, error) {
	conns, err := parseConnections(input)
	if err != nil {
		return 0, 0, fmt.Errorf("parse connections: %s", err)
	}

	width := int64(math.Sqrt(float64(len(conns))))
	grid := NewGrid(width)

	var curCorner int64
	for n, c := range conns {
		if len(c) == 2 {
			curCorner = n
		}
	}

	findNextNode := func(node, prev int64) int64 {
		for con := range conns[node] {
			if con != prev && len(conns[con]) != 4 {
				return con
			}
		}

		return -1
	}

	findNextDir := func(c1, c2, edge int64) int64 {
		nextEdge := findNextNode(edge, c1)

		connAdjA := conns[c2]
		connAdjB := conns[nextEdge]

		for k := range connAdjA {
			if k == edge {
				continue
			}

			if _, ok := connAdjB[k]; ok {
				return k
			}
		}

		return -1
	}

	// Start from the corner; Work our way through.
	// As we fill in the grid, we remove connections.
	y := int64(0)
	x := int64(1)
	dx := int64(1)
	dy := int64(0)

	cornerNeighbors := slices.Collect(maps.Keys(conns[curCorner]))
	curNode := cornerNeighbors[0]

	for len(conns) > 1 {
		var (
			nxCorner int64
			nxNode   int64
		)

		nxCorner = findNextCorner(conns, curCorner)
		nxNode = findNextDir(curCorner, nxCorner, curNode)

		// Do one spiral
		prev := curCorner
		for curCorner != curNode {
			grid.Set(x, y, curNode)

			new := findNextNode(curNode, prev)

			x += dx
			y += dy

			if len(conns[new]) == 2 {
				// Corner detected, switch directions
				dx, dy = -dy, dx
			}

			// Advance
			prev = curNode
			curNode = new
		}

		grid.Set(x, y, curNode)

		// grid.Print()
		// fmt.Printf("----------------------------------\n")

		conns.Skin()
		x += 2
		y += 1

		curCorner = nxCorner
		curNode = nxNode
	}

	grid.Set(width/2, width/2, takeOneKey(conns))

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

			if x, y, ok := GridGood(gTransformed, coords, target); ok {
				return x, y, nil
			}
		}

		g = Rotated(g)
	}

	return 0, 0, fmt.Errorf("No solution found")
}

// Find next corner by taking instersection of two adjacent edge pieces connections.
func findNextCorner(conns ConnectionMap, corner int64) int64 {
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
	return -1
}

func GridGood(g Grid, coords []coord, target int64) (v1, v2 int64, ok bool) {
	x1, y1 := g.GetCoord(coords[0].id)

	dx, dy := coords[0].x-x1, coords[0].y-y1

	for _, c := range coords[1:] {
		fx, fy := g.GetCoord(c.id)
		if fx+dx != c.x || fy+dy != c.y {
			return 0, 0, false
		}
	}

	tx, ty := g.GetCoord(target)

	return tx + dx, ty + dy, true
}
