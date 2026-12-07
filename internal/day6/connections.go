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

func (c ConnectionMap) removeNode(node int64) {
	existing, ok := c[node]
	if !ok {
		// Already deleted
		return
	}

	delete(c, node)

	// Remove inverse connections from other nodes
	for e := range existing {
		delete(c[e], node)
	}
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

	e1, e2 := c.findEdges(corners[0])
	oriented = append(oriented, e1[len(e1)-1])
	oriented = append(oriented, e2[len(e2)-1])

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
			prev = cur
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
	e2 = append(e2, prev)
	for len(c[cur]) != 2 {
		// append edge
		e2 = append(e2, cur)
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
			prev = cur
			cur = next
			break
		}
	}
	// Append last corner
	e2 = append(e2, cur)

	return e1, e2
}

// Skin removes the outer layer (corners + edges) from the connection map.
func (c ConnectionMap) Skin() {
	toRemove := []int64{}
	for from, toSet := range c {
		// 2 connections == corner
		// 3 connections == edge
		// 4 connections == inner
		if len(toSet) == 3 || len(toSet) == 2 {
			toRemove = append(toRemove, from)
		}
	}

	for _, r := range toRemove {
		outGoingEdges := c[r]
		delete(c, r)
		// Remove reciprocal edges
		for e := range outGoingEdges {
			out, ok := c[e]
			if ok {
				delete(out, r)
			}
		}
	}
}

func takeOneKey[K comparable, V any](m map[K]V) K {
	for k := range m {
		return k
	}

	var k K
	return k
}
