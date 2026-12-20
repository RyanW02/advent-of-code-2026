package challenge

import (
	"fmt"
	"strings"
)

type Grid struct {
	cols [][]Slot
}

type Slot struct {
	grid  *Grid
	x     int
	y     int
	Value int
}

func NewGrid(size int) Grid {
	if size%2 == 0 {
		panic("Grid size must be an odd number")
	}

	grid := Grid{}

	cols := make([][]Slot, size)
	for x := range cols {
		cols[x] = make([]Slot, size)
		for y := range cols[x] {
			cols[x][y].grid = &grid
			cols[x][y].x = x
			cols[x][y].y = y
		}
	}

	grid.cols = cols
	return grid
}

func (s *Slot) Up() *Slot {
	if s.y <= 0 {
		return nil
	}

	return &s.grid.cols[s.x][s.y-1]
}

func (s *Slot) Down() *Slot {
	if s.y >= len(s.grid.cols[s.x])-1 {
		return nil
	}

	return &s.grid.cols[s.x][s.y+1]
}

func (s *Slot) Left() *Slot {
	if s.x <= 0 {
		return nil
	}

	return &s.grid.cols[s.x-1][s.y]
}

func (s *Slot) Right() *Slot {
	if s.x >= len(s.grid.cols)-1 {
		return nil
	}

	return &s.grid.cols[s.x+1][s.y]
}

func (g *Grid) TopLeft() *Slot {
	return &g.cols[0][0]
}

func (g *Grid) TopRight() *Slot {
	return &g.cols[len(g.cols)-1][0]
}

func (g *Grid) BottomLeft() *Slot {
	return &g.cols[0][len(g.cols[0])-1]
}

func (g *Grid) BottomRight() *Slot {
	return &g.cols[len(g.cols)-1][len(g.cols[len(g.cols)-1])-1]
}

func (g *Grid) Middle() *Slot {
	row := g.cols[len(g.cols)/2]
	return &row[len(row)/2]
	// return &g.cols[len(g.cols)/2][len(g.cols[len(g.cols)/2])]
}

func (g *Grid) At(x, y int) *Slot {
	return &g.cols[x][y]
}

func (g Grid) String() string {
	var builder strings.Builder
	for y := 0; y < len(g.cols); y++ {
		for x := 0; x < len(g.cols[y]); x++ {
			builder.WriteString(fmt.Sprintf("%05d", g.cols[x][y].Value))

			if x < len(g.cols[x])-1 {
				builder.WriteString(" - ")
			}
		}

		if y < len(g.cols)-1 {
			builder.WriteString("\n")

			for i := 0; i < len(g.cols[y]); i++ {
				builder.WriteString("  |     ")
			}

			builder.WriteString("\n")
		}
	}

	return builder.String()
}
