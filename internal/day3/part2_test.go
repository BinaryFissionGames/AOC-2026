package day3

import "testing"

func TestPart2(t *testing.T) {
	input := `#######
#######
#######
#######
#######
#######
#######
`

	a, err := Part2([]byte(input))
	if err != nil {
		t.Fatalf("Part2: %s", err)
	}

	if a != "There are 196 squares in the map" {
		t.Fatalf("Expecetd 196, got \"%s\"", a)
	}

}
