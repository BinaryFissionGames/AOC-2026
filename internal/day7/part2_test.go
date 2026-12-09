package day7

import "testing"

func TestPart2(t *testing.T) {
	input := `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`
	out, err := Part2([]byte(input))
	if err != nil {
		t.FailNow()
	}

	if out != "Shovel is at: 10185,13797" {
		t.Fatalf("Got: %s", out)
	}
}

func TestPart2G(t *testing.T) {
	input := `D is +0,-1 from C
E is +1,+0 from D
`
	out, err := Part2([]byte(input))
	if err != nil {
		t.FailNow()
	}

	if out != "Shovel is at: 10185,13797" {
		t.Fatalf("Got: %s", out)
	}
}
