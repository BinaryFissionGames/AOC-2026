package day1

import (
	"aoc_2026/internal/common"
	"fmt"
	"slices"
)

func Part1(input []byte) (string, error) {
	intNums, err := common.LinesToIntSlice(common.LineSeparatedData(input))
	if err != nil {
		return "", fmt.Errorf("parse data: %w", err)
	}

	// Map of int -> appearences
	countsMap := map[int]int{}
	for _, val := range intNums {
		countsMap[val] = countsMap[val] + 1
	}

	type count struct {
		num         int
		appearances int
	}

	counts := []count{}
	for k, v := range countsMap {
		counts = append(counts, count{num: k, appearances: v})
	}

	slices.SortFunc(counts, func(a count, b count) int {
		return b.appearances - a.appearances
	})

	out := fmt.Sprintf("%d * %d * %d = %d", counts[0].num, counts[1].num, counts[2].num, counts[0].num*counts[1].num*counts[2].num)

	return out, nil
}
