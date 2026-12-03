package day2

import "testing"

func TestPart1(t *testing.T) {
	input1 := []byte("obbvb")

	out1, err := Part1(input1)
	if err != nil {
		t.FailNow()
	}

	if out1 != "The robot moves 16 waypoints" {
		t.Fatalf("Got: %s", out1)
	}
}
