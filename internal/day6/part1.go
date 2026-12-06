package day6

import (
	"fmt"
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
