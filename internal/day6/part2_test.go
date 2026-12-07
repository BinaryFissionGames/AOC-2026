package day6

import "testing"

func TestPart2EX(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

	coords := []coord{
		{id: 1, x: 11, y: 20},
		{id: 2, x: 10, y: 22},
		{id: 3, x: 12, y: 20},
	}

	x, y, err := part2Parameterized([]byte(input), coords, 7)
	if err != nil {
		t.Fatalf("Failed: %s", err)
	}

	if x != 12 || y != 22 {
		t.Fatalf("Got: %d,%d", x, y)
	}

	// t.FailNow()
}
