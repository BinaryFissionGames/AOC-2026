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
		// Remove anything with 3 & 2 connections - we continually
		// apply this rule until we eventually have something with 0 connections.
		// Basically, we are paring away the border each iteration, until we are left
		// with a single number
		conns.Skin()

		if len(conns) == 1 {
			break
		}
	}

	return fmt.Sprintf("Center node: %d", takeOneKey(conns)), nil
}
