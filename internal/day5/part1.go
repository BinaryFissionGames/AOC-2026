package day5

import "fmt"

func Part1(input []byte) (string, error) {
	instr, err := ParseInstructions(input)
	if err != nil {
		return "", fmt.Errorf("Parse instructions: %w", err)
	}

	reachableNumbers := map[int64]struct{}{}
	sel := []Instr{}

	var recurse func()
	recurse = func() {
		if len(sel) <= 3 {
			// Reachable number
			acc := int64(0)
			for _, instr := range sel {
				instr.Run(&acc)
			}

			_, ok := reachableNumbers[acc]
			if !ok {
				//printInstrVal(sel, acc)
			}

			reachableNumbers[acc] = struct{}{}
		}

		if len(sel) >= 3 {
			return
		}

		for _, i := range instr {
			// Choose next one
			sel = append(sel, i)
			recurse()
			sel = sel[:len(sel)-1]

		}
	}

	recurse()

	var sum int64
	for v := range reachableNumbers {
		sum += v
	}

	return fmt.Sprintf("Sum: %d", sum), nil
}

func printInstrVal(i []Instr, acc int64) {
	fmt.Printf("%d: ", acc)
	for _, instr := range i {
		fmt.Printf("%s", instr)
	}
	fmt.Printf("\n")
}
