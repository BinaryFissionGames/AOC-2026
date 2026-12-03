package day3

import (
	"aoc_2026/internal/common"
	"fmt"
)

func Part1(input []byte) (string, error) {
	forest := common.LineSeparatedData(input)

	squares := 0
	for i, line := range forest[:len(forest)-1] {
		for j, v := range line[:len(line)-1] {
			if v != '#' {
				continue
			}

			// Check for a square with side length 1, 2, 3, etc up max length
		squareLoop:
			for c := range len(forest) - i - 1 {
				xOffset := i + c + 1
				yOffset := j + c + 1

				if xOffset >= len(forest) {
					break
				}

				if yOffset >= len(forest[0]) {
					break
				}

				// Check that expected positions are '#'
				switch {
				case forest[xOffset][j] != '#':
					continue squareLoop
				case forest[i][yOffset] != '#':
					continue squareLoop
				case forest[xOffset][yOffset] != '#':
					continue squareLoop
				}

				squares += 1
			}
		}
	}

	return fmt.Sprintf("There are %d squares in the map", squares), nil
}
