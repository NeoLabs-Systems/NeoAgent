package situations

import "math"

// factors are a matrix split into a lower and an upper triangle. Most of a circuit is
// not connected with each other, so only what is not zero is kept.
type factors struct {
	order        []int // which row of the right side comes first
	lower, upper [][]entry
	diagonal     []float64
	spare        []float64
}

type entry struct {
	column int
	value  float64
}

// factorise uses the matrix up.
func factorise(m [][]float64) *factors {
	size := len(m)
	f := &factors{order: make([]int, size), lower: make([][]entry, size), upper: make([][]entry, size), diagonal: make([]float64, size), spare: make([]float64, size)}
	for i := range f.order {
		f.order[i] = i
	}
	for c := range m {
		best := c
		for r := c + 1; r < size; r++ {
			if math.Abs(m[r][c]) > math.Abs(m[best][c]) {
				best = r
			}
		}
		m[c], m[best] = m[best], m[c]
		f.order[c], f.order[best] = f.order[best], f.order[c]
		for r := c + 1; r < size; r++ {
			if m[r][c] == 0 {
				continue
			}
			m[r][c] /= m[c][c]
			for k := c + 1; k < size; k++ {
				m[r][k] -= m[r][c] * m[c][k]
			}
		}
	}
	for r, row := range m {
		f.diagonal[r] = row[r]
		for c, v := range row {
			switch {
			case v == 0:
			case c < r:
				f.lower[r] = append(f.lower[r], entry{c, v})
			case c > r:
				f.upper[r] = append(f.upper[r], entry{c, v})
			}
		}
	}
	return f
}

// solve replaces the right side by the answer.
func (f *factors) solve(right []float64) {
	x := f.spare
	for i, from := range f.order {
		x[i] = right[from]
		for _, e := range f.lower[i] {
			x[i] -= e.value * x[e.column]
		}
	}
	for i := len(x) - 1; i >= 0; i-- {
		for _, e := range f.upper[i] {
			x[i] -= e.value * x[e.column]
		}
		x[i] /= f.diagonal[i]
	}
	copy(right, x)
}
