package datasheet

import (
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

// page is one page: its words, and the rows they stand in.
type page struct {
	words []word
	rows  [][]int
	row   []int // of each word
	// plain is all of the text without look-alikes and white space, and owner the word
	// each character of it comes from.
	plain []rune
	owner []int
}

func newPage(all []word) *page {
	p := &page{words: all, rows: rows(all), row: make([]int, len(all))}
	for i, r := range p.rows {
		for _, w := range r {
			p.row[w] = i
			for _, c := range units.Plain(all[w].text) {
				p.plain, p.owner = append(p.plain, c), append(p.owner, w)
			}
		}
	}
	return p
}

// text is a row; a gap as wide as between the columns of a table shows as " | ".
func (p *page) text(row int) string {
	var out strings.Builder
	for i, w := range p.rows[row] {
		if i > 0 {
			before := p.words[p.rows[row][i-1]]
			if p.words[w].x0-before.x1 > 1.1*before.h() {
				out.WriteString(" |")
			}
			out.WriteByte(' ')
		}
		out.WriteString(p.words[w].text)
	}
	return out.String()
}

// find lists where a quote stands, as the words it covers. It can run over rows.
func (p *page) find(quote string) [][]int {
	want := []rune(units.Plain(quote))
	var out [][]int
	for i := 0; len(want) > 0 && i+len(want) <= len(p.plain); i++ {
		if slices.Equal(p.plain[i:i+len(want)], want) {
			out = append(out, slices.Compact(slices.Clone(p.owner[i:i+len(want)])))
			i += len(want) - 1
		}
	}
	return out
}

// say is the text of some words.
func (p *page) say(some []int) string {
	out := make([]string, len(some))
	for i, w := range some {
		out[i] = p.words[w].text
	}
	return strings.Join(out, " ")
}

// span is where some words begin and end from left to right.
func (p *page) span(some []int) (left, right float64) {
	return p.words[some[0]].x0, p.words[some[len(some)-1]].x1
}
