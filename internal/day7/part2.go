package day7

import (
	"errors"
	"fmt"
)

const toFind = "X"

type positionFact struct {
	Label string
	X, Y  int64
}

type relFact struct {
	L1, L2 string
	X, Y   int64
}

type relEqFact struct {
	// L1 -> L2 == L2 -> L3
	L1, L2, L3 string
}

func Part2(input []byte) (string, error) {
	instrs, err := ParseInstructions(input)
	if err != nil {
		return "", fmt.Errorf("parse input: %s", err)
	}

	positionFacts := []positionFact{}
	relFacts := []relFact{}
	relEqFacts := []relEqFact{}

	for _, instr := range instrs {
		switch instr.T {
		case At:
			positionFacts = append(positionFacts, positionFact{Label: instr.Label, X: instr.X, Y: instr.Y})
		case Between:
			relEqFacts = append(relEqFacts, relEqFact{L1: instr.RefA, L2: instr.Label, L3: instr.RefB})
		case Rel:
			relFacts = append(relFacts, relFact{L1: instr.RefA, L2: instr.Label, X: instr.X, Y: instr.Y})
		}
	}

	graph := newGraph()
	for _, r := range relFacts {
		graph.AddEdge(r.L1, r.L2, coord{r.X, r.Y})
	}

	for _, f := range positionFacts {
		ok := graph.CalculatePositions(f.Label, coord{f.X, f.Y})
		if ok {
			// Fact applied.
			continue
		}

		// No existing graph knows of the node. So we should create a new one with just this node.
		graph.AddSingleNode(f.Label, coord{f.X, f.Y})
	}

	// Combine all graphs that we just filled out positions for.
	graph.CombineAbs()

	madeProgress := true
	for madeProgress {
		madeProgress = false

		remainingRelFacts := make([]relEqFact, 0, len(relEqFacts))
		for _, f := range relEqFacts {
			d1, ok := graph.FindDistance(f.L1, f.L2)
			if ok {
				// Can apply fact to graph
				graph.AddEdge(f.L2, f.L3, d1)
				madeProgress = true
				continue
			}

			d2, ok := graph.FindDistance(f.L2, f.L3)
			if ok {
				// Can apply fact to graph
				graph.AddEdge(f.L1, f.L2, d2)
				madeProgress = true
				continue
			}

			d3, ok := graph.FindDistance(f.L1, f.L3)
			if ok {
				half := coord{d3.X / 2, d3.Y / 2}
				// Can apply fact to graph
				graph.AddEdge(f.L1, f.L2, half)
				graph.AddEdge(f.L2, f.L3, half)
				madeProgress = true
				continue
			}

			// Could not apply fact to graph
			remainingRelFacts = append(remainingRelFacts, f)
		}

		relEqFacts = remainingRelFacts
	}

	// graph.PrintAllNodes()

	// fmt.Printf("Rel EQ facts in graph: ")
	// for _, r := range relEqFacts {
	// 	fmt.Printf("%6s(%t) is between %6s(%t) and %6s(%t)\n", r.L2, graph.HasNode(r.L2), r.L1, graph.HasNode(r.L1), r.L3, graph.HasNode(r.L3))
	// }

	// Find graph with the X
	xSubgraph, ok := graph.GetSubGraphWithNode(toFind)
	if !ok {
		return "", fmt.Errorf("No subgraph with no X")
	}

	for _, pos := range positionFacts {
		if !xSubgraph.HasNode(pos.Label) {
			continue
		}

		dist := xSubgraph.Distance(pos.Label, toFind)
		return fmt.Sprintf("X is at %d,%d", pos.X+dist.X, pos.Y+dist.Y), nil
	}

	return "", errors.New("No absolute position found in subgraph")
}
