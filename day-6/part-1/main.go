package main

import (
	"fmt"
	"math"

	"github.com/RyanW02/advent-of-code-2026/common/pkg/set"
	challenge "github.com/RyanW02/advent-of-code-2026/day-6"
)

func main() {
	nodes := challenge.ParseInput()

	allValues := set.NewSet[int]()
	for _, node := range nodes {
		allValues.Add(node.Value)
		for _, edge := range node.Edges {
			allValues.Add(edge)
		}
	}

	nodesToEdges := make(map[int]set.Set[int])
	for _, node := range nodes {
		indexedEdges, ok := nodesToEdges[node.Value]
		if !ok {
			indexedEdges = set.NewSet[int]()
			nodesToEdges[node.Value] = indexedEdges
		}

		for _, edge := range node.Edges {
			indexedEdges.Add(edge)

			inverseIndex, ok := nodesToEdges[edge]
			if !ok {
				inverseIndex = set.NewSet[int]()
				nodesToEdges[edge] = inverseIndex
			}
			inverseIndex.Add(node.Value)
		}
	}

	gridSize := int(math.Sqrt(float64(allValues.Len())))
	grid := challenge.NewGrid(gridSize)

	// Corner candidates are nodes which have 2 edges
	cornerCandidates := make([]int, 0)
	for node, edges := range nodesToEdges {
		if edges.Len() == 2 {
			cornerCandidates = append(cornerCandidates, node)
		}
	}

	if len(cornerCandidates) != 4 {
		panic("Expected 4 corner candidates")
	}

	placed := set.NewSet[int]()

	// Assign corners
	cornerSlots := []*challenge.Slot{grid.TopLeft(), grid.TopRight(), grid.BottomLeft(), grid.BottomRight()}
	for i := 0; i < len(cornerSlots); i++ {
		cornerSlots[i].Value = cornerCandidates[i]
		placed.Add(cornerCandidates[i])
	}

	// Border candidates are nodes which have 3 edges
	borderCandidates := make([]int, 0)
	for node, edges := range nodesToEdges {
		if edges.Len() == 3 {
			borderCandidates = append(borderCandidates, node)
		}
	}

	// Walk the border
	walkBorder(placed, nodesToEdges, borderCandidates, grid.TopLeft(), grid.TopRight(), func(s *challenge.Slot) *challenge.Slot {
		return s.Right()
	})

	walkBorder(placed, nodesToEdges, borderCandidates, grid.TopRight(), grid.BottomRight(), func(s *challenge.Slot) *challenge.Slot {
		return s.Down()
	})

	walkBorder(placed, nodesToEdges, borderCandidates, grid.BottomRight(), grid.BottomLeft(), func(s *challenge.Slot) *challenge.Slot {
		return s.Left()
	})

	walkBorder(placed, nodesToEdges, borderCandidates, grid.BottomLeft(), grid.TopLeft(), func(s *challenge.Slot) *challenge.Slot {
		return s.Up()
	})

	// Greedily assign the rest of them - this algorithm seems to work 50% of the time. I unfortunately don't have
	// the time to invest to debug the algorithm.
	for x := 1; x < gridSize-1; x++ {
	outer:
		for y := 1; y < gridSize-1; y++ {
			slot := grid.At(x, y)
			requiredEdges := set.NewSet[int]()

			edgeFns := []func() *challenge.Slot{slot.Up, slot.Down, slot.Left, slot.Right}
			for _, edgeFn := range edgeFns {
				if edge := edgeFn(); edge != nil && edge.Value != 0 {
					requiredEdges.Add(edge.Value)
				}
			}

			// TODO: Optimise
			for node, edges := range nodesToEdges {
				if placed.Contains(node) {
					continue
				}

				for requireEdge := range requiredEdges.Seq() {
					if !edges.Contains(requireEdge) {
						continue
					}
				}

				slot.Value = node
				placed.Add(node)
				continue outer
			}

			panic("Couldn't find a node :(")
		}
	}

	fmt.Println(grid)
}

func walkBorder(
	placed set.Set[int],
	nodesToEdges map[int]set.Set[int],
	borderCandidates []int,
	start, stop *challenge.Slot,
	nextFn func(*challenge.Slot) *challenge.Slot,
) {
	prev := start
	for slot := nextFn(start); slot != stop; slot = nextFn(slot) {
		// Find a candidate that connects to the previous node
		nextCandidates := nodesToEdges[prev.Value]
		for _, candidate := range borderCandidates {
			if nextCandidates.Contains(candidate) && !placed.Contains(candidate) {
				slot.Value = candidate
				placed.Add(candidate)
				break
			}
		}

		if slot.Value == 0 {
			panic("Couldn't find a candidate")
		}

		prev = slot
	}
}
