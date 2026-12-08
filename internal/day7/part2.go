package day7

import (
	"fmt"
)

type labelPair struct {
	L1, L2 string
}

func newLabelPair(l1, l2 string) labelPair {
	if l1 > l2 {
		return labelPair{L1: l2, L2: l1}
	}

	return labelPair{L1: l1, L2: l2}
}

func Part2(input []byte) (string, error) {
	instrs, err := ParseInstructions(input)
	if err != nil {
		return "", fmt.Errorf("parse input: %s", err)
	}

	posMap := map[string]coord{}

	queue := make([]Instr, 0)
	distQueue := make([]Instr, 0)
	dependents := map[string][]Instr{}
	rel := map[string][]Instr{}
	distBetween := map[labelPair]coord{}

	for _, instr := range instrs {
		switch instr.T {
		case At:
			queue = append(queue, instr)
		case Between:
			dependents[instr.Label] = append(dependents[instr.Label], instr)
			dependents[instr.RefA] = append(dependents[instr.RefA], instr)
			dependents[instr.RefB] = append(dependents[instr.RefB], instr)
		case Rel:
			dependents[instr.Label] = append(dependents[instr.Label], instr)
			dependents[instr.RefA] = append(dependents[instr.RefA], instr)
			rel[instr.Label] = append(rel[instr.Label], instr)
			rel[instr.RefA] = append(rel[instr.RefA], instr)
			distQueue = append(distQueue, instr)

			// TODO: not reflexive relation
			distBetween[newLabelPair(instr.Label, instr.RefA)] = coord{X: instr.X, Y: instr.Y}
		}
	}

	// for len(distQueue) != 0 {
	// 	// Find pairs, try adding one, add to queue + dist between
	// 	i := queue[0]
	// 	queue = queue[1:]

	// 	relLabel := rel[i.Label]

	// }

	for len(queue) != 0 {
		i := queue[0]
		queue = queue[1:]

		calculatedLabel := ""
		switch i.T {
		case At:
			calculatedLabel = i.Label
			posMap[calculatedLabel] = coord{X: i.X, Y: i.Y}
		case Rel:
			lPos, okPos := posMap[i.Label]
			dep, ok := posMap[i.RefA]

			switch {
			case ok:
				calculatedLabel = i.Label
				posMap[calculatedLabel] = coord{X: i.X + dep.X, Y: i.Y + dep.Y}
			case okPos:
				calculatedLabel = i.RefA
				posMap[calculatedLabel] = coord{X: lPos.X - i.X, Y: lPos.Y - i.Y}
			}

		case Between:
			lPos, okPos := posMap[i.Label]
			depA, okA := posMap[i.RefA]
			depB, okB := posMap[i.RefB]

			switch {
			case okA && okB:
				calculatedLabel = i.Label
				posMap[calculatedLabel] = coord{X: (depA.X + depB.X) / 2, Y: (depA.Y + depB.Y) / 2}
			case okPos && okB:
				calculatedLabel = i.RefA
				difX := lPos.X - depB.X
				difY := lPos.Y - depB.Y
				posMap[calculatedLabel] = coord{X: lPos.X + difX, Y: lPos.Y + difY}
			case okPos && okA:
				calculatedLabel = i.RefB
				difX := lPos.X - depA.X
				difY := lPos.Y - depA.Y
				posMap[calculatedLabel] = coord{X: lPos.X + difX, Y: lPos.Y + difY}
			}

		}

		// Add dependents if we can process
		for _, dep := range dependents[calculatedLabel] {
			if canProcess(dep, posMap) {
				queue = append(queue, dep)
			}
		}
	}

	fmt.Printf("found %d positions\n", len(posMap))

	allLabels := map[string]struct{}{}
	for _, i := range instrs {
		allLabels[i.Label] = struct{}{}
	}

	fmt.Printf("have %d labels\n", len(allLabels))

	for _, instr := range instrs {
		printProcess(instr, posMap)
	}

	return fmt.Sprintf("X is at: %s", posMap["X"]), nil
}

func canProcess(instr Instr, posMap map[string]coord) bool {
	switch instr.T {
	case Between:
		refs := []string{instr.Label, instr.RefA, instr.RefB}
		numResolved := 0
		for _, ref := range refs {
			if _, ok := posMap[ref]; ok {
				numResolved++
			}
		}

		return numResolved == 2

	case Rel:
		refs := []string{instr.Label, instr.RefA}
		numResolved := 0
		for _, ref := range refs {
			if _, ok := posMap[ref]; ok {
				numResolved++
			}
		}

		return numResolved == 1
	}

	return true
}

func printProcess(instr Instr, posMap map[string]coord) {
	var refs []string
	switch instr.T {
	case Between:
		refs = []string{instr.Label, instr.RefA, instr.RefB}
	case Rel:
		refs = []string{instr.Label, instr.RefA}
	case At:
		refs = []string{instr.Label}
	}

	numResolved := 0
	for _, ref := range refs {
		if _, ok := posMap[ref]; ok {
			numResolved++
		}
	}

	if len(refs) != numResolved && numResolved != 0 {
		fmt.Printf("%s - Resolved: %d\n", instr.orig, numResolved)
	}

}

func nextDist(i1, i2 Instr)
