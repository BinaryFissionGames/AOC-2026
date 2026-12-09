package day7

import (
	"fmt"
	"maps"
)

type Graph struct {
	trees []*Tree
}

func newGraph() Graph {
	return Graph{
		trees: make([]*Tree, 0),
	}
}

func (g *Graph) AddEdge(n1, n2 string, c coord) {
	// Look for subgraph containing either n1 or n2
	for i, t := range g.trees {
		if !t.HasNode(n1) && !t.HasNode(n2) {
			continue
		}

		// Found tree to put the new edge in, add it here
		t.AddEdge(n1, n2, c)

		// Combine any subgraphs with overlap
		newSlice := make([]*Tree, 0, len(g.trees))
		for j, t2 := range g.trees {
			if j == i {
				newSlice = append(newSlice, t2)
				continue
			}

			if !t2.HasNode(n1) && !t2.HasNode(n2) {
				newSlice = append(newSlice, t2)
				continue
			}

			// Combine t2 into cur tree
			// Exclude from new list
			t.CombineInto(t2)
		}

		g.trees = newSlice
		return
	}

	// No subgraph contains either node. Construct a new tree.
	t := newTree()
	t.AddEdge(n1, n2, c)
	g.trees = append(g.trees, t)
}

func (g Graph) CalculatePositions(n string, pos coord) bool {
	for _, t := range g.trees {
		if t.HasNode(n) {
			t.CalculatePositions(n, pos)
			return true
		}
	}

	return false
}

// Combine any subgraphs that have determined values
func (g *Graph) CombineAbs() {
	var firstAbs *Tree

	newSlice := make([]*Tree, 0, len(g.trees))
	for _, t := range g.trees {
		if !t.hasAbs {
			newSlice = append(newSlice, t)
			continue
		}

		if firstAbs == nil {
			newSlice = append(newSlice, t)
			firstAbs = t
			continue
		}

		// Step 1: Calculate abs distance between any two nodes.
		n1, c1 := firstAbs.TakeOneNode()
		n2, c2 := t.TakeOneNode()

		// Step 2: Add edge connecting the two trees
		firstAbs.AddEdge(n1, n2, coord{c2.X - c1.X, c2.Y - c1.Y})

		// Step 3: Combine trees into one
		firstAbs.CombineInto(t)
	}

	g.trees = newSlice
}

func (g Graph) FindDistance(n1, n2 string) (coord, bool) {
	for _, t := range g.trees {
		// Find tree with both nodes
		if !t.HasNode(n1) || !t.HasNode(n2) {
			continue
		}

		return t.Distance(n1, n2), true
	}

	return coord{}, false
}

func (g Graph) GetSubGraphWithNode(n string) (*Tree, bool) {
	for _, t := range g.trees {
		if t.HasNode(n) {
			return t, true
		}
	}

	return nil, false
}

func (g Graph) HasNode(n string) bool {
	for _, t := range g.trees {
		if t.HasNode(n) {
			return true
		}
	}

	return false
}

func (g Graph) PrintAllNodes() {
	for i, t := range g.trees {
		fmt.Printf("%3d: ", i)
		t.PrintNodes()
		fmt.Printf("\n")
	}
	fmt.Printf("--------------------------------------\n")
}

func (g *Graph) AddSingleNode(n string, c coord) {
	g.trees = append(g.trees, newSingleNodeTree(n, c))
}

type Tree struct {
	hasAbs bool
	nodes  map[string]coord
	edges  map[string]map[string]coord
}

func newTree() *Tree {
	return &Tree{
		nodes: map[string]coord{},
		edges: map[string]map[string]coord{},
	}
}

func newSingleNodeTree(n string, c coord) *Tree {
	return &Tree{
		hasAbs: true,
		nodes:  map[string]coord{n: c},
		edges:  map[string]map[string]coord{},
	}
}

func (t Tree) AddEdge(n1, n2 string, c coord) {
	n1Abs, n1Ok := t.nodes[n1]
	n2Abs, n2Ok := t.nodes[n2]

	switch {
	case t.hasAbs && n1Ok:
		t.nodes[n2] = coord{n1Abs.X + c.X, n1Abs.Y + c.Y}
	case t.hasAbs && n2Ok:
		t.nodes[n1] = coord{n2Abs.X - c.X, n2Abs.Y - c.Y}
	default:
		t.nodes[n1] = coord{}
		t.nodes[n2] = coord{}
	}

	n1Edges, ok := t.edges[n1]
	if !ok {
		n1Edges = map[string]coord{}
		t.edges[n1] = n1Edges
	}

	n2Edges, ok := t.edges[n2]
	if !ok {
		n2Edges = map[string]coord{}
		t.edges[n2] = n2Edges
	}

	n1Edges[n2] = c
	n2Edges[n1] = c.Neg()
}

func (t Tree) Weight(n1, n2 string) (coord, bool) {
	e1, ok := t.edges[n1]
	if !ok {
		return coord{}, false
	}

	c, ok := e1[n2]
	return c, ok
}

func (t Tree) HasNode(n string) bool {
	_, ok := t.nodes[n]
	return ok
}

func (t Tree) CombineInto(other *Tree) {
	maps.Copy(t.nodes, other.nodes)
	maps.Copy(t.edges, other.edges)
}

func (t Tree) Distance(n1, n2 string) coord {
	if !t.HasNode(n1) || !t.HasNode(n2) {
		return coord{}
	}

	// Go from n1 -> n2 doing BFS
	dist := map[string]coord{n1: {}}
	queue := []string{n1}

	for len(queue) != 0 {
		n := queue[0]
		queue = queue[1:]

		d := dist[n]

		for next, e := range t.edges[n] {
			if _, ok := dist[next]; ok {
				// Already visited
				continue
			}

			distToNext := coord{e.X + d.X, e.Y + d.Y}
			if next == n2 {
				return distToNext
			}

			dist[next] = distToNext
			queue = append(queue, next)
		}
	}

	return coord{}
}

func (t *Tree) CalculatePositions(n1 string, c coord) {
	if t.hasAbs {
		// Nothing to do, added edges will price already.
		return
	}

	// Do BFS, settting coords as you find them
	t.nodes[n1] = c
	visited := map[string]struct{}{}
	queue := []string{n1}

	for len(queue) != 0 {
		n := queue[0]
		queue = queue[1:]
		visited[n] = struct{}{}

		abs := t.nodes[n]

		for next, e := range t.edges[n] {
			if _, ok := visited[next]; ok {
				// Already visited
				continue
			}

			t.nodes[next] = coord{e.X + abs.X, e.Y + abs.Y}
			queue = append(queue, next)
		}
	}

	t.hasAbs = true
}

func (t Tree) TakeOneNode() (string, coord) {
	for n, c := range t.nodes {
		return n, c
	}

	return "", coord{}
}

func (t Tree) PrintNodes() {
	for n := range t.nodes {
		fmt.Printf("%s ", n)
	}
}
