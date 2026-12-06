package day6

import (
	"aoc_2026/internal/common"
	"fmt"
	"strconv"
	"strings"
)

func Part1(input []byte) (string, error) {
	conns, err := parseConnections(input)
	if err != nil {
		return "", fmt.Errorf("parse connections: %s", err)
	}

	for {
		// Remove anything with 3 connections - we continually
		// apply this rule until we eventually have something with 0 connections.
		// Basically, we are paring away the border each iteration, until we are left
		// with either a line or a single number
		toRemove := []int64{}
		for from, toSet := range conns {
			// 2 connections == corner
			// 3 connections == edge
			// 4 connections == inner
			if len(toSet) == 3 || len(toSet) == 2 {
				toRemove = append(toRemove, from)
			}
		}

		for _, c := range toRemove {
			outGoingEdges := conns[c]
			delete(conns, c)
			// Remove reciprocal edges
			for e := range outGoingEdges {
				out, ok := conns[e]
				if ok {
					delete(out, c)
				}
			}
		}

		if len(conns) == 1 {
			break
		}
	}

	// Grab only node left
	var left int64
	for k := range conns {
		left = k
		break
	}

	return fmt.Sprintf("Center node: %d", left), nil
}

func addConnection(conns map[int64]map[int64]struct{}, from, to int64) {
	existing, ok := conns[from]
	if !ok {
		existing = map[int64]struct{}{}
		conns[from] = existing
	}
	existing[to] = struct{}{}
}

func parseConnections(input []byte) (map[int64]map[int64]struct{}, error) {
	conns := map[int64]map[int64]struct{}{}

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
			addConnection(conns, from, toInt)
			addConnection(conns, toInt, from)
		}
	}

	return conns, nil
}
