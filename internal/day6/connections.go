package day6

import (
	"aoc_2026/internal/common"
	"fmt"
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
