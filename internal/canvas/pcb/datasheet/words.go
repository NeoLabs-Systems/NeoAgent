package datasheet

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

// word is a piece of text without a gap, with the box around it. A turned one runs
// in another direction than the rest of the page.
type word struct {
	text           string
	x0, y0, x1, y1 float64
	turned         bool
}

func (w word) cx() float64 { return (w.x0 + w.x1) / 2 }
func (w word) cy() float64 { return (w.y0 + w.y1) / 2 }
func (w word) h() float64  { return w.y1 - w.y0 }

// words puts characters together.
func words(chars []glyph) []word {
	var upright, slanted []glyph
	for _, g := range chars {
		if g.angle > 3 || g.angle < -3 {
			slanted = append(slanted, g)
		} else {
			upright = append(upright, g)
		}
	}
	out := turnedWords(slanted)
	for _, p := range joinSubscripts(pieces(upright)) {
		out = append(out, p.word)
	}
	for i := range out {
		out[i].text = tidy(out[i].text)
	}
	return out
}

// tidy gives look-alike characters the same form, as quotes get it too.
func tidy(s string) string {
	return strings.Map(func(c rune) rune {
		if c == utf8.RuneError || c == '|' {
			return c
		}
		if f, ok := units.Fold(c); ok {
			return f
		}
		return ' '
	}, norm.NFKC.String(s))
}

// turnedWords follows the characters in the order they were written, as long as they
// go on in the same direction.
func turnedWords(chars []glyph) []word {
	var out []word
	open := false
	var last glyph
	for _, g := range chars {
		if strings.TrimSpace(g.text) == "" {
			open = false
			continue
		}
		half := 0.4 * g.size
		box := word{g.text, g.x - half, g.y - half, g.x + half, g.y + half, true}
		if open && g.angle == last.angle && g.seq == last.seq+1 && math.Hypot(g.x-last.x, g.y-last.y) < 1.3*g.size {
			w := &out[len(out)-1]
			w.text += g.text
			w.x0, w.y0, w.x1, w.y1 = min(w.x0, box.x0), min(w.y0, box.y0), max(w.x1, box.x1), max(w.y1, box.y1)
		} else {
			out = append(out, box)
		}
		open, last = true, g
	}
	return out
}

// piece is a word with the baseline and the size of its font.
type piece struct {
	word
	base, size float64
}

// pieces sorts upright characters into baselines and splits those at gaps.
func pieces(chars []glyph) []piece {
	slices.SortStableFunc(chars, func(a, b glyph) int { return cmp.Or(cmp.Compare(a.y, b.y), cmp.Compare(a.x, b.x)) })
	type baseline struct {
		y, size float64
		chars   []glyph
	}
	var lines []baseline
	for _, g := range chars {
		at := -1
		for i := len(lines) - 1; i >= 0 && i >= len(lines)-6; i-- {
			large := max(lines[i].size, g.size)
			if math.Abs(lines[i].y-g.y) < 0.12*large && math.Abs(lines[i].size-g.size) < 0.35*large {
				at = i
				break
			}
		}
		if at < 0 {
			at = len(lines)
			lines = append(lines, baseline{y: g.y, size: g.size})
		}
		lines[at].chars = append(lines[at].chars, g)
	}
	var out []piece
	for _, l := range lines {
		slices.SortStableFunc(l.chars, func(a, b glyph) int { return cmp.Compare(a.x, b.x) })
		open := false
		for i, g := range l.chars {
			if i > 0 {
				// Bold is sometimes faked by writing twice, a little apart. The letters of a
				// ligature stand on one place too, but follow each other.
				if before := l.chars[i-1]; before.text == g.text && math.Abs(before.x-g.x) < 0.06*l.size && g.seq != before.seq+1 {
					continue
				}
			}
			if strings.TrimSpace(g.text) == "" {
				open = false
				continue
			}
			if open && g.x-out[len(out)-1].x1 < 0.18*l.size {
				p := &out[len(out)-1]
				p.text += g.text
				p.x1 = max(p.x1, g.end)
				continue
			}
			out = append(out, piece{word{text: g.text, x0: g.x, x1: g.end, y0: l.y - 0.72*l.size, y1: l.y + 0.2*l.size}, l.y, l.size})
			open = true
		}
	}
	return out
}

// joinSubscripts puts a small, shifted piece to the word left of it: V and IN make
// VIN.
func joinSubscripts(all []piece) []piece {
	slices.SortStableFunc(all, func(a, b piece) int { return cmp.Compare(a.x0, b.x0) })
	used := make([]bool, len(all))
	var out []piece
	// small finds the piece that hangs on the end of p, -1 without one.
	small := func(p piece) int {
		if last, _ := utf8.DecodeLastRuneInString(p.text); last != ')' && !unicode.IsLetter(last) {
			return -1
		}
		first, _ := slices.BinarySearchFunc(all, p.x1-0.15*p.size, func(q piece, x float64) int { return cmp.Compare(q.x0, x) })
		for i := first; i < len(all) && all[i].x0 < p.x1+0.16*p.size; i++ {
			q, shift := all[i], math.Abs(all[i].base-p.base)
			if !used[i] && q.size < 0.88*p.size && q.size > 0.4*p.size && shift > 0.02*p.size && shift < 0.6*p.size {
				return i
			}
		}
		return -1
	}
	for i, p := range all {
		if used[i] {
			continue
		}
		used[i] = true
		for next := small(p); next >= 0; next = small(p) {
			q := all[next]
			used[next] = true
			p.text += q.text
			p.x1, p.y0, p.y1 = q.x1, min(p.y0, q.y0), max(p.y1, q.y1)
		}
		out = append(out, p)
	}
	slices.SortStableFunc(out, func(a, b piece) int { return cmp.Or(cmp.Compare(a.base, b.base), cmp.Compare(a.x0, b.x0)) })
	return out
}

// rows groups words that stand on one height, from left to right.
func rows(all []word) [][]int {
	order := make([]int, len(all))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(all[a].cy(), all[b].cy()) })
	type row struct {
		y, h  float64 // h is 0 for a turned word, which has a row of its own
		words []int
	}
	var found []row
	for _, i := range order {
		w := all[i]
		if w.turned {
			found = append(found, row{y: w.cy(), words: []int{i}})
			continue
		}
		at := -1
		for j := len(found) - 1; j >= 0 && j >= len(found)-8; j-- {
			if found[j].h > 0 && math.Abs(found[j].y-w.cy()) < 0.35*max(found[j].h, w.h()) {
				at = j
				break
			}
		}
		if at < 0 {
			at = len(found)
			found = append(found, row{y: w.cy(), h: w.h()})
		}
		found[at].words = append(found[at].words, i)
	}
	slices.SortStableFunc(found, func(a, b row) int { return cmp.Compare(a.y, b.y) })
	out := make([][]int, len(found))
	for i, r := range found {
		slices.SortStableFunc(r.words, func(a, b int) int { return cmp.Compare(all[a].x0, all[b].x0) })
		out[i] = r.words
	}
	return out
}
