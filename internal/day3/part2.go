package day3

import (
	"fmt"
)

func Part2(input []byte) (string, error) {
	forest := NewForest(input)

	squares := 0
	for x := range forest.Width() - 1 {
		for y := range forest.Height() - 1 {

			pos := Vec2{X: x, Y: y}
			if forest.GetCoordVec(pos) != '#' {
				continue
			}

			// Calculate a vector within a 90 degree swath
			// Do not include any offset vector where x == 0
			for vecX := 1; x+vecX < forest.Width(); vecX++ {
				for vecY := 0; y+vecY < forest.Height(); vecY++ {
					// 2, 4
					vec := Vec2{X: vecX, Y: vecY}
					perpVec := vec.Rotate90()
					diagVec := AddVec2(vec, perpVec)

					p1 := AddVec2(pos, vec)
					p2 := AddVec2(pos, perpVec)
					p3 := AddVec2(pos, diagVec)

					// Check all points are within bounds
					switch {
					case !forest.WithinBoundsVec(p1),
						!forest.WithinBoundsVec(p2),
						!forest.WithinBoundsVec(p3):
						continue
					}

					// Check that expected positions are '#'
					switch {
					case forest.GetCoordVec(p1) != '#':
						continue
					case forest.GetCoordVec(p2) != '#':
						continue
					case forest.GetCoordVec(p3) != '#':
						continue
					}

					squares += 1
				}
			}
		}
	}

	return fmt.Sprintf("There are %d squares in the map", squares), nil
}
