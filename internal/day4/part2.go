package day4

import (
	"bytes"
	"errors"
	"fmt"
)

func Part2(input []byte) (string, error) {
	barcode := string(bytes.Trim(bytes.ReplaceAll(input, []byte("\n"), []byte("")), "\n "))

	for i := range len(barcode) {
		l := i + 1
		if checkSize(l, barcode) {
			return fmt.Sprintf("Instructions: %d", l), nil
		}
	}

	return "", errors.New("No solution (should be unreachable)")
}
