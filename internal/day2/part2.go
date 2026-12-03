package day2

import (
	"bytes"
	"fmt"
)

func Part2(input []byte) (string, error) {
	input = bytes.Trim(input, " \n\t")

	// We want to move as far as possible;
	// This means making all r moves, all v moves, all b moves, etc
	// So we move 6 * num_r + 5 + 6 * (num_v - 1) + 5 + 6 * (num_b - 1) etc
	// First move to any letter takes 5, then subsequent ones take six.
	// If we skip one, the + 5 becomes + 4 on the next one instead, etc.

	counts := map[byte]int{}
	for _, b := range input {
		counts[b] = counts[b] + 1
	}

	total := 0
	skips := 0
	for _, b := range []byte{'r', 'v', 'b', 'g', 'y', 'o'} {
		c := counts[b]
		if c == 0 {
			// Handle case where we are missing a letter.
			skips += 1
			continue
		}

		firstMove := 6 - skips
		subsequentMoves := 6 * (c - 1)

		total += firstMove + subsequentMoves
		skips = 1
	}

	return fmt.Sprintf("The robot moves %d waypoints", total), nil
}
