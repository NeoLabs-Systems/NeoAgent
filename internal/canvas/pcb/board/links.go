package board

import "github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"

// Links says which pieces of copper of a net hang together. The pieces are numbered:
// first the copper, then the fills.
type Links struct{ parent []int }

// Link finds out what touches what. Pieces have to overlap a little to count.
func Link(copper []Copper, fills []Fill, fillNet int) *Links {
	l := &Links{parent: make([]int, len(copper)+len(fills))}
	boxes := make([]geom.Box, len(copper))
	for i := range l.parent {
		l.parent[i] = i
	}
	for i, c := range copper {
		boxes[i] = c.Shape.Box()
	}
	const enough = -0.02
	for i, a := range copper {
		for j := range i {
			b := copper[j]
			if a.Net == b.Net && a.Net != NoNet && a.Shares(b) && boxes[i].Gap(boxes[j]) <= 0 && a.Shape.Gap(b.Shape) < enough {
				l.Join(i, j)
			}
		}
		if a.Net != fillNet {
			continue
		}
		for j, f := range fills {
			if a.On[f.Layer] && f.Gap(a.Shape, 0) < 0 {
				l.Join(i, len(copper)+j)
			}
		}
	}
	return l
}

// Shares says whether two pieces of copper are on the same layer.
func (c Copper) Shares(o Copper) bool { return c.On[Top] && o.On[Top] || c.On[Back] && o.On[Back] }

// Root is the same number for all pieces that hang together.
func (l *Links) Root(i int) int {
	for l.parent[i] != i {
		l.parent[i] = l.parent[l.parent[i]]
		i = l.parent[i]
	}
	return i
}

// Join connects two pieces.
func (l *Links) Join(i, j int) { l.parent[l.Root(i)] = l.Root(j) }
