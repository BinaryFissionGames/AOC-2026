package day5

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
)

type InstrType int

const (
	Append InstrType = iota
	Mult
	Div
	Replace
	Oct
	Bksp
)

type Instr struct {
	T    InstrType
	ValA int64
	ValB int64

	orig string
}

func (i Instr) Run(acc *int64) {
	switch i.T {
	case Append:
		*acc = *acc*10 + i.ValA
	case Mult:
		*acc = *acc * i.ValA
	case Div:
		*acc = *acc / i.ValA
	case Replace:
		if *acc == 0 && i.ValA == 0 {
			// Straight replacement
			*acc = i.ValB
			return
		}

		new := int64(0)
		p := int64(1)
		for p <= *acc {
			digit := (*acc % (p * 10)) / p
			if digit == i.ValA {
				digit = i.ValB
			}

			new += digit * p

			p *= 10
		}

		*acc = new

	case Oct:
		// TODO: find a better solution than this
		octStr := strconv.FormatInt(*acc, 8)
		*acc, _ = strconv.ParseInt(octStr, 10, 64)
	case Bksp:
		*acc = *acc / 10
	}
}

func (i Instr) String() string {
	return i.orig
}

type ParseFunc func(string) (Instr, bool)

var (
	appendRegex    = regexp.MustCompile(`\[(\d)\]`)
	multRegex      = regexp.MustCompile(`\[\*(\d)\]`)
	divRegex       = regexp.MustCompile(`\[/(\d)\]`)
	replaceRegex   = regexp.MustCompile(`\[(\d)->(\d)\]`)
	octRegex       = regexp.MustCompile(`\[oct\]`)
	backspaceRegex = regexp.MustCompile(`\[bksp\]`)
)

var parseFuncs = []ParseFunc{
	OneValParseFunc(Append, appendRegex),
	OneValParseFunc(Mult, multRegex),
	OneValParseFunc(Div, divRegex),
	TwoValParseFunc(Replace, replaceRegex),
	ZeroValParseFunc(Oct, octRegex),
	ZeroValParseFunc(Bksp, backspaceRegex),
}

func ParseInstructions(input []byte) ([]Instr, error) {
	input = bytes.Trim(input, "\n ")
	inputSlice := bytes.Split(input, []byte(" "))

	instructions := make([]Instr, 0, len(inputSlice))
outer:
	for _, by := range inputSlice {
		for _, pf := range parseFuncs {
			instr, ok := pf(string(by))
			if ok {
				instructions = append(instructions, instr)
				continue outer
			}
		}

		// Could not parse
		return nil, fmt.Errorf("Could not parse instr %s", by)
	}

	return instructions, nil
}

func ZeroValParseFunc(ty InstrType, r *regexp.Regexp) ParseFunc {
	return func(v string) (Instr, bool) {
		matches := r.FindStringSubmatch(v)
		if len(matches) != 1 {
			return Instr{}, false
		}

		return Instr{
			T:    ty,
			orig: matches[0],
		}, true
	}
}

func OneValParseFunc(ty InstrType, r *regexp.Regexp) ParseFunc {
	return func(v string) (Instr, bool) {
		matches := r.FindStringSubmatch(v)
		if len(matches) != 2 {
			return Instr{}, false
		}

		vA, err := strconv.ParseInt(matches[1], 10, 64)
		if err != nil {
			return Instr{}, false
		}

		return Instr{
			T:    ty,
			ValA: vA,
			orig: matches[0],
		}, true
	}
}

func TwoValParseFunc(ty InstrType, r *regexp.Regexp) ParseFunc {
	return func(v string) (Instr, bool) {
		matches := r.FindStringSubmatch(v)
		if len(matches) != 3 {
			return Instr{}, false
		}

		vA, err := strconv.ParseInt(matches[1], 10, 64)
		if err != nil {
			return Instr{}, false
		}

		vB, err := strconv.ParseInt(matches[2], 10, 64)
		if err != nil {
			return Instr{}, false
		}

		return Instr{
			T:    ty,
			ValA: vA,
			ValB: vB,
			orig: matches[0],
		}, true
	}
}
