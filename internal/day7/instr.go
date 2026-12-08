package day7

import (
	"aoc_2026/internal/common"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type InstrType int

const (
	At InstrType = iota
	Rel
	Between
)

type Instr struct {
	T InstrType

	Label string

	RefA, RefB string
	X, Y       int64

	orig string
}

func (i Instr) String() string {
	return i.orig
}

var (
	atRegex      = regexp.MustCompile(`([A-Z]+) is at (\d+),(\d+)`)
	betweenRegex = regexp.MustCompile(`([A-Z]+) is between ([A-Z]+) and ([A-Z]+)`)
	relRegex     = regexp.MustCompile(`([A-Z]+) is ([+-]\d+),([+-]\d+) from ([A-Z]+)`)
)

func ParseInstructions(input []byte) ([]Instr, error) {
	inputSlice := common.LineSeparatedData(input)

	instrs := make([]Instr, 0, len(inputSlice))

	for _, s := range inputSlice {
		switch {
		case strings.Contains(s, "is at"):
			m := atRegex.FindStringSubmatch(s)
			x, err := strconv.ParseInt(m[2], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("parse %s: %w", m[2], err)
			}

			y, err := strconv.ParseInt(m[3], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("parse %s: %w", m[3], err)
			}

			instrs = append(instrs, Instr{
				T:     At,
				Label: m[1],
				X:     x,
				Y:     y,
				orig:  s,
			})

		case strings.Contains(s, "is between"):
			m := betweenRegex.FindStringSubmatch(s)
			instrs = append(instrs, Instr{
				T:     Between,
				Label: m[1],
				RefA:  m[2],
				RefB:  m[3],
				orig:  s,
			})

		default:
			m := relRegex.FindStringSubmatch(s)
			x, err := strconv.ParseInt(m[2], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("parse %s: %w", m[2], err)
			}

			y, err := strconv.ParseInt(m[3], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("parse %s: %w", m[3], err)
			}

			instrs = append(instrs, Instr{
				T:     Rel,
				Label: m[1],
				RefA:  m[4],
				X:     x,
				Y:     y,
				orig:  s,
			})
		}
	}

	return instrs, nil
}
