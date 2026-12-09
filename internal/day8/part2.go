package day8

import (
	"aoc_2026/internal/common"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func Part2(input []byte) (string, error) {
	lines := common.LineSeparatedData(input)

	_, seedStr, _ := strings.Cut(lines[0], ":")
	_, startStr, _ := strings.Cut(lines[1], ":")
	_, lengthStr, _ := strings.Cut(lines[2], ":")

	seedStr = strings.Trim(seedStr, " \n")
	startStr = strings.Trim(startStr, " \n")
	lengthStr = strings.Trim(lengthStr, " \n")

	start, err := strconv.ParseInt(startStr, 10, 64)
	if err != nil {
		return "", fmt.Errorf("parse start: %w", err)
	}

	length, err := strconv.ParseInt(lengthStr, 10, 64)
	if err != nil {
		return "", fmt.Errorf("parse length: %w", err)
	}

	seedLen := int64(len(seedStr))
	start += 100000000000000

	// start = start - 1

	pass := []byte{}
	for curChar := start; curChar < start+length; curChar++ {
		s := curChar
		for s >= seedLen {
			iter := iterForChar(s, seedLen)
			o := s - iterStart(iter, seedLen)
			s = charForIter(iter, o)
		}
		if s == 0 {
			// Don't understand why I get 0 here. Empirically find it means I need to take the last letter of seed str.
			pass = append(pass, []byte(seedStr)[len(seedStr)-1])
		} else {
			pass = append(pass, []byte(seedStr)[s-1])
		}

	}

	return fmt.Sprintf("Password: %s", pass), nil
}

func charForIter(iter, offset int64) int64 {
	return iter + (iter - offset)
}

func iterForChar(n, seedLen int64) int64 {
	if n <= seedLen {
		return 0
	}

	c := -2 * (n - seedLen - 1)
	s := 1 + math.Sqrt(1-4*float64(c))
	return int64(s / 2)
}

func iterStart(iter, seedLen int64) int64 {
	return seedLen + (iter * (iter - 1) / 2)
}
