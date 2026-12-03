package day3

import (
	"aoc_2026/internal/common"
	"fmt"
)

func Part2(input []byte) (string, error) {
	forest := common.LineSeparatedData(input)

	squares := 0
	for y, line := range forest[:len(forest)-1] {
		for x, v := range line[:len(line)-1] {
			if v != '#' {
				continue
			}

			// Calculate a vector within a 90 degree swath
			// Do not include any ofset vector where x == 0
			for vecX := 1; x+vecX < len(forest[0]); vecX++ {
			innerLoop:
				for vecY := 0; y+vecY < len(forest); vecY++ {
					// 2, 4
					// Calculate perpendicular vector
					perpX, perpY := -vecY, vecX
					// Calculate diagonal vector by adding the two side vectors
					diagX, diagY := vecX+perpX, vecY+perpY

					if x+perpX >= len(forest[0]) ||
						x+perpX < 0 {
						continue
					}

					if y+perpY >= len(forest) ||
						y+perpY < 0 {
						continue
					}

					if x+diagX >= len(forest[0]) ||
						x+diagX < 0 {
						continue
					}

					if y+diagY >= len(forest) ||
						y+diagY < 0 {
						continue
					}

					// Check that expected positions are '#'
					switch {
					case forest[y+vecY][x+vecX] != '#':
						continue innerLoop
					case forest[y+perpY][x+perpX] != '#':
						continue innerLoop
					case forest[y+diagY][x+diagX] != '#':
						continue innerLoop
					}

					squares += 1
				}
			}
		}
	}

	return fmt.Sprintf("There are %d squares in the map", squares), nil
}
