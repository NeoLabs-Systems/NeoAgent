package ink

import (
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// headers prints the names of all header pins and what each header is for. It lists
// the headers without room for the names of their pins.
func (s *sheet) headers() []string {
	var headers []int
	for i, c := range s.d.Comps {
		if c.Kind == board.Header {
			headers = append(headers, i)
		}
	}
	back := s.save()
	for _, height := range []float64{board.InkHeight, smallHeight} {
		if len(s.pinsOf(headers, height)) == 0 {
			s.purposes(headers, height)
			return nil
		}
		back()
	}
	unnamed := s.pinsOf(headers, smallHeight)
	s.purposes(headers, smallHeight)
	return unnamed
}

// pinsOf names the pins of headers on the side towards the middle of the board, or on
// the other one. It lists the headers that have no room.
func (s *sheet) pinsOf(headers []int, height float64) []string {
	var unnamed []string
	for _, i := range headers {
		court := s.court(i)
		inwards := 1.0
		if at := court.Middle(); court.W() > court.H() && at[1] >= s.l.Outline.H/2 || court.W() <= court.H() && at[0] >= s.l.Outline.W/2 {
			inwards = -1
		}
		if !s.pins(i, height, inwards, 0.2) && !s.pins(i, height, -inwards, 0.2) {
			unnamed = append(unnamed, s.d.Comps[i].Ref)
		}
	}
	return unnamed
}

// purposes prints what the headers are for, above or below them, for all or for none.
func (s *sheet) purposes(headers []int, height float64) {
	back := s.save()
	for _, i := range headers {
		if text := s.d.Comps[i].Text; text != "" && !s.purpose(i, text, height) {
			back()
			return
		}
	}
}

func (s *sheet) purpose(comp int, text string, height float64) bool {
	court := s.court(comp)
	long := Width(text, height) / 2
	// Flush with the pads if possible, otherwise as close to that as it fits.
	along := []float64{court.Lo[0] + 0.7 + long, court.Hi[0] - 0.7 - long}
	for i := range 40 {
		along = append(along, court.Middle()[0]+swing(i)*0.25)
	}
	for _, x := range along {
		for _, y := range []float64{court.Hi[1] + height/2 + 0.35, court.Lo[1] - height/2 - 0.35} {
			box, ok := s.put(word{text: text, at: geom.Point{x, y}, height: height, width: board.InkWidth, own: comp, air: 0.2})
			if ok {
				s.labels = append(s.labels, Label{text, comp, "", s.layer, box, height})
				return true
			}
		}
	}
	return false
}

// title prints the name of the board and its version, as large as they fit and close
// to the middle. A name can go on two lines.
func (s *sheet) title() {
	back := s.save()
	for _, height := range []float64{2.4, 2, 1.7, 1.4, 1.2, 1} {
		for _, name := range [][]string{{s.d.Name}, halves(s.d.Name)} {
			for i := range int(s.l.Outline.H / 0.5) {
				if s.titleAt(s.l.Outline.H/2+swing(i)*0.5, name, height) {
					return
				}
				back()
			}
		}
	}
}

// halves splits a name where its two lines come out most alike. One that has no place
// for that stays whole.
func halves(name string) []string {
	best := []string{name}
	for i, c := range name {
		if i == 0 || i == len(name)-1 || !strings.ContainsRune(" -_", c) {
			continue
		}
		lines := []string{name[:i], name[i+1:]}
		if longest(lines) < longest(best) {
			best = lines
		}
	}
	return best
}

func longest(lines []string) float64 {
	out := 0.0
	for _, line := range lines {
		out = max(out, Width(line, 1))
	}
	return out
}

// titleAt prints the title with the middle of its first line at a height of the board.
func (s *sheet) titleAt(y float64, name []string, height float64) bool {
	const air, between = 0.8, 0.6
	others := s.taken[:len(s.taken):len(s.taken)]
	var boxes []geom.Box
	line := func(text string, height, width float64) bool {
		if len(boxes) > 0 {
			y -= height / 2
		}
		// The lines belong together, so they do not keep each other away.
		s.taken = others
		box, ok := s.put(word{text: text, at: geom.Point{s.l.Outline.W / 2, y}, height: height, width: width, own: board.NoComp, air: air})
		s.labels = append(s.labels, Label{text, board.NoComp, "", s.layer, box, height})
		boxes = append(boxes, box)
		y -= height/2 + between
		return ok
	}
	for _, text := range name {
		if !line(text, height, max(height*0.13, board.InkWidth)) {
			return false
		}
	}
	version := strings.TrimLeft(s.d.Version, "vV")
	if version != "" && !line("V"+version, max(height*0.55, smallHeight), board.InkWidth) {
		return false
	}
	s.taken = append(others, boxes...)
	return true
}
