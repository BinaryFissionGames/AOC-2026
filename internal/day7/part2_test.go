package day7

import "testing"

func TestPart2(t *testing.T) {
	input := `A is at 1,1
A is between X and C
A is +17,-161 from C
`
	out, err := Part2([]byte(input))
	if err != nil {
		t.FailNow()
	}

	if out != "Shovel is at: 10185,13797" {
		t.Fatalf("Got: %s", out)
	}
}
