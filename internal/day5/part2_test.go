package day5

import "testing"

func TestPart2(t *testing.T) {
	input := `[9] [*9] [/2] [1->9] [oct] [bksp]
`

	out, err := Part2([]byte(input))
	if err != nil {
		t.FailNow()
	}

	if out != "Sum: 35332647" {
		t.Fatalf("Got: %s", out)
	}
}
