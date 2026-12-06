package day6

import (
	"aoc_2026/internal/common"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

type ConnectionMap map[int64]map[int64]struct{}

func parseConnections(input []byte) (ConnectionMap, error) {
	conns := ConnectionMap{}

	inputSlice := common.LineSeparatedData(input)
	for _, in := range inputSlice {
		target, rest, ok := strings.Cut(in, "-")
		if !ok {
			return nil, fmt.Errorf("no target in %s", in)
		}

		from, err := strconv.ParseInt(target, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("could not parse from %s: %s", target, err)
		}

		for _, to := range strings.Split(rest, ",") {
			toInt, err := strconv.ParseInt(to, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("could not parse to")
			}

			// Set connecteions both directions
			conns.addConnection(from, toInt)
			conns.addConnection(toInt, from)
		}
	}

	return conns, nil
}

func (c ConnectionMap) addConnection(from, to int64) {
	existing, ok := c[from]
	if !ok {
		existing = map[int64]struct{}{}
		c[from] = existing
	}
	existing[to] = struct{}{}
}

func (c ConnectionMap) findCorners() []int64 {
	corners := make([]int64, 0, 4)
	for n, out := range c {
		if len(out) == 2 {
			corners = append(corners, n)
		}
	}

	return corners
}

// Orient corners such that the first corner is the top left,
// the next is the top right,
// then the bottom left,
// and finally the bottom right.
// Also calculates width while we are at it.
func (c ConnectionMap) orientCorners(corners []int64) (oriented []int64) {
	oriented = make([]int64, 0, 4)

	// Assume first is top left
	oriented = append(oriented, corners[0])
	connectedTopLeft := c[oriented[0]]

	directions := slices.Collect(maps.Keys(connectedTopLeft))
	// Go any arbitary direction; We want to find another corner - that will be our top right
	cur := directions[0]
	for slices.Contains(corners, cur) {
		// For each edge node visited, add one width.
		dirs := c[cur]
		for next := range dirs {
			if len(c[next]) == 4 {
				continue
			}

			// next has 3 or 2 connections
			cur = next
			break
		}
	}

	oriented = append(oriented, cur)

	// Same as above, just going in the other direction from the corner
	cur = directions[1]
	for slices.Contains(corners, cur) {
		dirs := c[cur]
		for next := range dirs {
			if len(c[next]) == 4 {
				continue
			}

			// next has 3 or 2 connections
			cur = next
			break
		}
	}

	// Leftover corner is the bottom right
	for _, c := range corners {
		if !slices.Contains(oriented, c) {
			oriented = append(oriented, c)
		}
	}

	return oriented
}

func (c ConnectionMap) findEdges(corner int64) (e1, e2 []int64) {
	cornerConnected := c[corner]

	e1, e2 = make([]int64, 0), make([]int64, 0)

	directions := slices.Collect(maps.Keys(cornerConnected))

	// Construct edge 1
	prev := corner
	cur := directions[0]
	// append first corner
	e1 = append(e1, prev)
	for len(c[cur]) != 2 {
		// append edge
		e1 = append(e1, cur)
		dirs := c[cur]
		for next := range dirs {
			if next == prev {
				// don't travel backwards
				continue
			}
			if len(c[next]) == 4 {
				continue
			}

			// next has 3 or 2 connections
			cur = prev
			cur = next
			break
		}
	}
	// Append last corner
	e1 = append(e1, cur)

	// Construct edge 2
	prev = corner
	cur = directions[1]
	// append first corner
	e2 = append(e1, prev)
	for len(c[cur]) != 2 {
		// append edge
		e2 = append(e1, cur)
		dirs := c[cur]
		for next := range dirs {
			if next == prev {
				// don't travel backwards
				continue
			}
			if len(c[next]) == 4 {
				continue
			}

			// next has 3 or 2 connections
			cur = prev
			cur = next
			break
		}
	}
	// Append last corner
	e2 = append(e1, cur)

	return e1, e2
}

func takeOneKey[K comparable, V any](m map[K]V) K {
	for k := range m {
		return k
	}

	var k K
	return k
}
