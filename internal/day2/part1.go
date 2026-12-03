package day2

import (
	"bytes"
	"fmt"
)

var offsets = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func Part1(input []byte) (string, error) {
	input = bytes.Trim(input, " \n\t")

	// Start on 'r'
	currentOffset := int(0)
	totalDist := 0
	for _, instr := range input {
		nextOffset := offsets[instr]
		distance := nextOffset - currentOffset
		if distance <= 0 {
			// Move to next repeating roygbiv chunk instead of backwards or staying still
			distance += len(offsets)
		}

		totalDist += distance
		currentOffset = nextOffset
	}

	return fmt.Sprintf("The robot moves %d waypoints", totalDist), nil
}
