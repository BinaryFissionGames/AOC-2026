package common

import (
	"fmt"
	"strconv"
	"strings"
)

// Parse data into lines, stripping out empty lines
func LineSeparatedData(data []byte) []string {
	strs := strings.Split(string(data), "\n")
	strsOut := make([]string, 0, len(strs))

	for _, s := range strs {
		if len(s) == 0 {
			continue
		}

		strsOut = append(strsOut, strings.TrimSpace(s))
	}

	return strsOut
}

// Parse []string to []int
func LinesToIntSlice(strs []string) ([]int, error) {
	linesAsInt := make([]int, 0, len(strs))

	for _, s := range strs {
		i, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("failed to parse %s: %w", s, err)
		}

		linesAsInt = append(linesAsInt, i)
	}

	return linesAsInt, nil
}

// Parse blocks of double newline separated data to [][]string
// e.g.
// 1 2 3
// 4 5 6
//
// 3 2 1
// 6 5 4
func DoubleNewlineSeperated(data []byte) [][]string {
	chunks := strings.Split(string(data), "\n\n")
	out := make([][]string, 0, len(chunks))

	for _, chunk := range chunks {
		out = append(out, LineSeparatedData([]byte(chunk)))
	}

	return out
}

// Parse separated strings into integers
// e.g. 1 2 3 4 -> []{1, 2, 3, 4}
func SeparatedInts(str string, sep string) ([]int, error) {
	intsAsStr := strings.Split(str, sep)

	out := make([]int, 0, len(intsAsStr))
	for _, s := range intsAsStr {
		s := strings.TrimSpace(s)
		if len(s) == 0 {
			continue
		}
		i, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("failed to parse %s: %w", s, err)
		}
		out = append(out, i)
	}

	return out, nil
}
