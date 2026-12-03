package day3

import (
	"fmt"
)

func Part1(input []byte) (string, error) {
	forest := NewForest(input)

	squares := 0
	for x := range forest.Width() - 1 {
		for y := range forest.Height() - 1 {
			if forest.GetCoord(x, y) != '#' {
				continue
			}

			// Check for a square with side length 1, 2, 3, etc up max length
			for sideLength := range forest.Width() - x - 1 {
				xOffset := x + sideLength + 1
				yOffset := y + sideLength + 1

				if !forest.WithinBounds(xOffset, yOffset) {
					continue
				}

				// Check that expected positions are '#'
				switch {
				case forest.GetCoord(xOffset, y) != '#':
					continue
				case forest.GetCoord(x, yOffset) != '#':
					continue
				case forest.GetCoord(xOffset, yOffset) != '#':
					continue
				}

				squares += 1
			}
		}
	}

	return fmt.Sprintf("There are %d squares in the map", squares), nil
}
