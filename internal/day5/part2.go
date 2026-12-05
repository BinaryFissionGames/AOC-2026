package day5

import "fmt"

func Part2(input []byte) (string, error) {
	instr, err := ParseInstructions(input)
	if err != nil {
		return "", fmt.Errorf("Parse instructions: %w", err)
	}

	reachableNumbers := map[int64]struct{}{
		0: struct{}{},
	}
	var recurse func(acc int64)
	recurse = func(acc int64) {
		for _, i := range instr {
			newAcc := acc
			i.Run(&newAcc)

			if acc == newAcc {
				// redundant instruction
				continue
			}

			if newAcc >= 10000 {
				// Button would cause us to go over 4 digits, so does nothing
				continue
			}

			if _, ok := reachableNumbers[newAcc]; ok {
				// We've already seen this number, no need to recurse on it again.
				continue
			}

			// Number is new and does not hit any of our pruning rules; See what paths we can make from here.
			reachableNumbers[newAcc] = struct{}{}

			recurse(newAcc)
		}
	}

	recurse(0)

	var sum int64
	for v := range reachableNumbers {
		sum += v
	}

	return fmt.Sprintf("Sum: %d", sum), nil
}
