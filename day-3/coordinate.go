package challenge

import "fmt"

type Coordinate struct {
	X int
	Y int
}

func newCoordinate(x, y int) Coordinate {
	return Coordinate{
		X: x,
		Y: y,
	}
}

func (c Coordinate) String() string {
	return fmt.Sprintf("(%d, %d)", c.X, c.Y)
}

func FindSquares(cols [][]Cell) [][]Coordinate {
	var maxX, maxY int
	trees := make([]Coordinate, 0)
	for i, col := range cols {
		if i > maxY {
			maxY = i
		}

		if len(col) > 0 && len(col)-1 > maxX {
			maxX = len(col) - 1
		}

		for j, cell := range col {
			if cell == Tree {
				trees = append(trees, newCoordinate(j, i))
			}
		}
	}

	xIndex := make(map[int]map[int]struct{})
	yIndex := make(map[int]map[int]struct{})
	for _, tree := range trees {
		if _, ok := xIndex[tree.X]; !ok {
			xIndex[tree.X] = make(map[int]struct{})
		}
		xIndex[tree.X][tree.Y] = struct{}{}

		if _, ok := yIndex[tree.Y]; !ok {
			yIndex[tree.Y] = make(map[int]struct{})
		}
		yIndex[tree.Y][tree.X] = struct{}{}
	}

	var squares [][]Coordinate
	for _, tree := range trees {
		for y := tree.Y + 1; y <= maxY; y++ {
			if _, ok := yIndex[y][tree.X]; ok {
				// There's a tree at (tree.X, tree.Y) and another tree at (tree.X, y)
				distance := y - tree.Y
				if _, ok := xIndex[tree.X+distance][tree.Y]; ok {
					if _, ok := xIndex[tree.X+distance][y]; ok {
						// There's a rectangle formed by trees at (tree.X, tree.Y), (tree.X, y), (tree.X+distance, tree.Y), and (tree.X+distance, y)
						squares = append(squares, []Coordinate{
							newCoordinate(tree.X, tree.Y),
							newCoordinate(tree.X, y),
							newCoordinate(tree.X+distance, tree.Y),
							newCoordinate(tree.X+distance, y),
						})
					}
				}
			}
		}
	}

	return squares
}
