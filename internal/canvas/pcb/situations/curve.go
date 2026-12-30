package situations

import "math"

// Curve is what the voltage of a net does in one of the situations, ready to be
// drawn.
type Curve struct {
	Name string    `json:"name"` // the situation: "plugging in", "start-up", "load step" or "short circuit"
	Net  string    `json:"net"`
	T    []float64 `json:"t"` // seconds, not evenly spaced
	V    []float64 `json:"v"`
	// Low and High are what the parts at the net allow in this situation, 0 where
	// no datasheet gives a limit.
	Low  float64 `json:"low,omitempty"`
	High float64 `json:"high,omitempty"`
}

// A curve is cut into this many pieces. Of each the lowest and the highest point
// stay, so that no peak is lost.
const pieces = 140

func (b *bench) curve(name string, net int, w *wave, low, high string) Curve {
	c := Curve{Name: name, Net: b.Nets[net].Name}
	if l, ok := b.limit(net, low); ok {
		c.Low = l.volts
	}
	if l, ok := b.limit(net, high); ok {
		c.High = l.volts
	}
	node, size := b.nodes[net], len(w.time)
	keep := func(i int) {
		c.T = append(c.T, math.Round(w.time[i]*1e9)/1e9)
		c.V = append(c.V, math.Round(w.volts[i][node]*1e4)/1e4)
	}
	keep(0)
	for p := range pieces {
		start, end := 1+p*(size-2)/pieces, 1+(p+1)*(size-2)/pieces
		if start == end {
			continue
		}
		low, high := start, start
		for i := start; i < end; i++ {
			if w.volts[i][node] < w.volts[low][node] {
				low = i
			}
			if w.volts[i][node] > w.volts[high][node] {
				high = i
			}
		}
		keep(min(low, high))
		if low != high {
			keep(max(low, high))
		}
	}
	keep(size - 1)
	return c
}
