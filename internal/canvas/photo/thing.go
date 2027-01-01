package photo

import (
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/studio"
)

// Thing is what stands before the camera.
type Thing struct {
	Bodies []render.Body
	// Groups are second names of the bodies; nil if they have none.
	Groups []string
	// From is the side it looks best from.
	From studio.Angle
	// Motion is nil if nothing moves.
	Motion *Motion
}

// Motion is how the bodies move while t runs from 0 to Until.
type Motion struct {
	Until, Seconds float64
	Places         func(t float64) []render.Place
}

// places is where the bodies are at a moment, nil for where they were made.
func (t Thing) places(at float64) []render.Place {
	if t.Motion == nil {
		return nil
	}
	return t.Motion.Places(at)
}

// only is the thing without its other bodies.
func (t Thing) only(wanted names) (Thing, error) {
	if len(wanted) == 0 {
		return t, nil
	}
	which, err := t.find(wanted)
	if err != nil {
		return t, err
	}
	out := Thing{Bodies: pick(t.Bodies, which), From: t.From}
	if t.Groups != nil {
		out.Groups = pick(t.Groups, which)
	}
	if t.Motion != nil {
		out.Motion = &Motion{Until: t.Motion.Until, Seconds: t.Motion.Seconds, Places: func(at float64) []render.Place {
			return pick(t.Motion.Places(at), which)
		}}
	}
	return out, nil
}

func pick[T any](from []T, which []int) []T {
	out := make([]T, len(which))
	for i, k := range which {
		out[i] = from[k]
	}
	return out
}

// find tells which bodies have one of these names.
func (t Thing) find(wanted names) ([]int, error) {
	var out []int
	var known []string
	for i, b := range t.Bodies {
		if slices.Contains(wanted, b.Name) || t.Groups != nil && t.Groups[i] != "" && slices.Contains(wanted, t.Groups[i]) {
			out = append(out, i)
		}
		if b.Name != "" && !slices.Contains(known, b.Name) {
			known = append(known, b.Name)
		}
	}
	if len(out) == 0 {
		return nil, wrong("none of these parts exists: %s. There are: %s", strings.Join(wanted, ", "), strings.Join(known, ", "))
	}
	return out, nil
}
