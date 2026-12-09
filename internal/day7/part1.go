package day7

import "fmt"

type coord struct {
	X, Y int64
}

func (c coord) Neg() coord {
	return coord{-c.X, -c.Y}
}

func (c coord) String() string {
	return fmt.Sprintf("%d,%d", c.X, c.Y)
}

func Part1(input []byte) (string, error) {
	instrs, err := ParseInstructions(input)
	if err != nil {
		return "", fmt.Errorf("parse input: %s", err)
	}

	posMap := map[string]coord{}

	queue := make([]Instr, 0)
	dependents := map[string][]Instr{}

	for _, instr := range instrs {
		switch instr.T {
		case At:
			queue = append(queue, instr)
		case Between:
			dependents[instr.RefA] = append(dependents[instr.RefA], instr)
			dependents[instr.RefB] = append(dependents[instr.RefB], instr)
		case Rel:
			dependents[instr.RefA] = append(dependents[instr.RefA], instr)
		}
	}

	for len(queue) != 0 {
		i := queue[0]
		queue = queue[1:]
		switch i.T {
		case At:
			posMap[i.Label] = coord{X: i.X, Y: i.Y}
		case Rel:
			dep := posMap[i.RefA]
			posMap[i.Label] = coord{X: i.X + dep.X, Y: i.Y + dep.Y}
		case Between:
			depA, ok := posMap[i.RefA]
			if !ok {
				continue
			}

			depB, ok := posMap[i.RefB]
			if !ok {
				continue
			}

			posMap[i.Label] = coord{X: (depA.X + depB.X) / 2, Y: (depA.Y + depB.Y) / 2}
		}

		// Add dependents
		queue = append(queue, dependents[i.Label]...)
	}

	return fmt.Sprintf("Shovel is at: %s", posMap["SHOVEL"]), nil
}
