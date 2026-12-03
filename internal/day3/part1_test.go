package day3

import "testing"

func TestPart1(t *testing.T) {
	input := `#####
#####
#####
#####
#####
`

	a, err := Part1([]byte(input))
	if err != nil {
		t.Fatalf("Part1: %s", err)
	}

	if a != "There are 30 squares in the map" {
		t.Fatalf("Expecetd 30, got \"%s\"", a)
	}

}
