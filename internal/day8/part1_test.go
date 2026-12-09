package day8

import "testing"

func TestPart1(t *testing.T) {
	input := `Seed: abcde
Password start: 60
Password length: 8
`
	out, err := Part1([]byte(input))
	if err != nil {
		t.Fatalf("Part1: %s", err)
	}

	if out != "Password: dceacbed" {
		t.Fatalf("Got: %s", out)
	}
}
