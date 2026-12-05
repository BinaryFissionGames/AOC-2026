package day5

import "testing"

func TestPart1(t *testing.T) {
	input := `[9] [*9] [/2] [1->9] [oct] [bksp]
`

	out, err := Part1([]byte(input))
	if err != nil {
		t.FailNow()
	}

	if out != "Sum: 4268" {
		t.Fatalf("Got: %s", out)
	}
}
