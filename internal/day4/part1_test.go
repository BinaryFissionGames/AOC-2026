package day4

import "testing"

func TestPart1(t *testing.T) {
	input := `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
`
	out, err := Part1([]byte(input))
	if err != nil {
		t.FailNow()
	}

	if out != "Instruction sum: 16" {
		t.Fatalf("Got: %s", out)
	}
}
