package day8

import "testing"

func TestPart2(t *testing.T) {
	input := `Seed: abcde
Password start: 60
Password length: 8
`
	out, err := Part2([]byte(input))
	if err != nil {
		t.Fatalf("Part1: %s", err)
	}

	if out != "Password: edebcaac" {
		t.Fatalf("Got: %s", out)
	}
}
