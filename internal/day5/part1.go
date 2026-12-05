package day5

import "fmt"

func Part1(input []byte) (string, error) {
	instr, err := ParseInstructions(input)
	if err != nil {
		return "", fmt.Errorf("Parse instructions: %w", err)
	}

	reachableNumbers := map[int64]struct{}{
		0: {},
	}

	var recurse func(acc, depth int64)
	recurse = func(acc, depth int64) {
		if depth > 3 {
			// Don't go deeper than 3
			return
		}

		for _, i := range instr {
			newAcc := acc
			i.Run(&newAcc)

			if acc == newAcc {
				// redundant instruction
				continue
			}

			// Number is new and does not hit any of our pruning rules; See what paths we can make from here.
			reachableNumbers[newAcc] = struct{}{}

			recurse(newAcc, depth+1)
		}
	}

	recurse(0, 1)

	var sum int64
	for v := range reachableNumbers {
		sum += v
	}

	return fmt.Sprintf("Sum: %d", sum), nil
}
