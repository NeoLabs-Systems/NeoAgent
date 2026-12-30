package readback

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// hole is one hole of a drill file; a and b are the same for a round one.
type hole struct {
	a, b     geom.Point
	diameter float64
}

// readDrills reads an Excellon file.
func readDrills(text string) ([]hole, error) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "M48") || !strings.Contains(text, "METRIC") || !strings.HasSuffix(text, "M30") {
		return nil, errors.New("the head or the end of the drill file is missing, or it is not in millimetres")
	}
	tools := map[string]float64{}
	var diameter float64
	var out []hole
	for _, row := range strings.Split(text, "\n") {
		row = strings.TrimSpace(row)
		switch {
		case strings.HasPrefix(row, "T"):
			name, size, defines := strings.Cut(row[1:], "C")
			if !defines {
				diameter = tools[name] // T0 puts the last one away
				continue
			}
			d, err := strconv.ParseFloat(size, 64)
			if err != nil {
				return nil, fmt.Errorf("the drill %q cannot be read", row)
			}
			tools[name] = d
		case strings.HasPrefix(row, "X"):
			from, to, long := strings.Cut(row, "G85")
			if !long {
				to = from
			}
			a, err := drillPoint(from)
			b, wrong := drillPoint(to)
			if err = errors.Join(err, wrong); err != nil {
				return nil, err
			}
			if diameter <= 0 {
				return nil, fmt.Errorf("the hole %q has no drill", row)
			}
			out = append(out, hole{a, b, diameter})
		}
	}
	return out, nil
}

func drillPoint(s string) (geom.Point, error) {
	x, y, _ := strings.Cut(strings.TrimPrefix(s, "X"), "Y")
	a, err := strconv.ParseFloat(x, 64)
	b, wrong := strconv.ParseFloat(y, 64)
	if err != nil || wrong != nil {
		return geom.Point{}, fmt.Errorf("the position %q cannot be read", s)
	}
	return geom.Point{a, b}, nil
}
