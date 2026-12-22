package main

import (
	"fmt"

	challenge "github.com/RyanW02/advent-of-code-2026/day-7"
)

type pt struct{ x, y float64 }

func main() {
	instructions := challenge.ParseInput()
	known := map[string]pt{}
	conflicts := 0

	set := func(e string, p pt) bool {
		if old, ok := known[e]; ok {
			if old != p {
				conflicts++
				fmt.Printf("conflict on %s: %v vs %v\n", e, old, p)
			}
			return false
		}
		known[e] = p
		return true
	}

	for changed := true; changed; {
		changed = false
		for _, in := range instructions {
			switch v := in.(type) {
			case challenge.AbsoluteInstruction:
				changed = set(v.Entity(), pt{float64(v.X), float64(v.Y)}) || changed
			case challenge.RelativeInstruction:
				d := pt{float64(v.OffsetX), float64(v.OffsetY)}
				if r, ok := known[v.RelativeEntity]; ok {
					changed = set(v.Entity(), pt{r.x + d.x, r.y + d.y}) || changed
				}
				if e, ok := known[v.Entity()]; ok {
					changed = set(v.RelativeEntity, pt{e.x - d.x, e.y - d.y}) || changed
				}
			case challenge.BetweenInstruction:
				e, eok := known[v.Entity()]
				a, aok := known[v.FirstEntity]
				b, bok := known[v.SecondEntity]
				switch {
				case aok && bok:
					changed = set(v.Entity(), pt{(a.x + b.x) / 2, (a.y + b.y) / 2}) || changed
				case eok && aok:
					changed = set(v.SecondEntity, pt{2*e.x - a.x, 2*e.y - a.y}) || changed
				case eok && bok:
					changed = set(v.FirstEntity, pt{2*e.x - b.x, 2*e.y - b.y}) || changed
				}
			}
		}
	}
	fmt.Println("known:", len(known), "conflicts:", conflicts)
	if p, ok := known["X"]; ok {
		fmt.Printf("X = %v,%v\n", p.x, p.y)
	} else {
		fmt.Println("X unresolved")
	}
}
