package day6

import "testing"

func TestPart2(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

	_, err := Part2([]byte(input))
	if err != nil {
		t.FailNow()
	}

	// if out != "Center node: 6" {
	// 	t.Fatalf("Got: %s", out)
	// }

	t.FailNow()
}
