package day8

import (
	"aoc_2026/internal/common"
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func Part1(input []byte) (string, error) {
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

	pass := []byte(seedStr)
	iter := 0
	for len(pass) < int(start+length) {
		len := iter + 1

		c := bytes.Clone(pass[iter : iter+len])
		slices.Reverse(c)

		pass = append(pass, c...)
		iter += 1
	}

	return fmt.Sprintf("Password: %s", pass[start-1:start+length-1]), nil
}
