package day4

import (
	"aoc_2026/internal/common"
	"fmt"
)

func Part1(input []byte) (string, error) {
	barcodes := common.LineSeparatedData(input)

	instrSum := 0
	for _, barcode := range barcodes {
		for i := range len(barcode) {
			l := i + 1
			if checkSize(l, barcode) {
				instrSum += l
				break
			}
		}
	}

	return fmt.Sprintf("Instruction sum: %d", instrSum), nil
}

func checkSize(size int, barcode string) bool {
	// init pattern as first i characters.
	// Some of these will be wildcards; We will fill in as we go along,
	// so we want this pattern to be mutable, hence []byte
	pattern := []byte(barcode[:size])

	// Template we just copied trivially is good to go, so we can start just after
	i := size
	// Check each subslice against the pattern.
	// As we go along, mutate pattern as the barcode constrains what the ? values MUST be in order to
	// satisfy the barcode.
	for {
		sliceEnd := i + size
		if sliceEnd > len(barcode) {
			sliceEnd = len(barcode)
		}

		barcodeSlice := barcode[i:sliceEnd]

		for i := range barcodeSlice {
			barcodeByte := barcodeSlice[i]
			patternByte := pattern[i]

			switch {
			case patternByte == barcodeByte: // OK
			case barcodeByte == '?': // OK, any value matches
			case patternByte == '?' && barcodeByte != '?': // barcodeByte constrains the wildcard to its specific value
				pattern[i] = barcodeByte
			case patternByte != barcodeByte: // No match
				return false
			}

		}

		if sliceEnd == len(barcode) {
			return true
		}

		i += size
	}
}
