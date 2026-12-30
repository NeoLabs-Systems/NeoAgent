package datasheet

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

// allPins is where a mistake is that is not about one pin.
const allPins = "pins"

// pinMistakes are what is wrong with the pins, by pin number or allPins.
type pinMistakes []struct{ at, text string }

func (m *pinMistakes) fail(at, text string) {
	*m = append(*m, struct{ at, text string }{at, text})
}

// provePins looks every number up beside its name.
func (d *Document) provePins(r *parts.Record) pinMistakes {
	var out pinMistakes
	src := r.PinSource
	var pages []string
	for _, n := range src.Pages {
		if n < 1 || n > len(d.pages) {
			out.fail(allPins, noPage(n, len(d.pages)).Error())
			return out
		}
		pages = append(pages, strconv.Itoa(n))
	}
	on := "page " + strings.Join(pages, ", ")
	switch {
	case len(src.Pages) == 0:
		out.fail(allPins, "pin_source needs the pages with the table or the drawing of the pins")
	case src.Mode == "image":
		if len(strings.TrimSpace(src.Image)) < 12 {
			out.fail(allPins, "image needs a sentence that says what can be seen, and where on the page")
		}
	case src.Mode == "table":
		d.pinTable(r, on, &out)
	case src.Mode == "drawing":
		// The caption can stand above or below its drawing: the side on which more pins
		// fit is the right one.
		below := d.pinDrawing(r, on, 1)
		if len(below) > 0 && src.Caption != "" {
			if above := d.pinDrawing(r, on, -1); len(above) < len(below) {
				below = above
			}
		}
		out = below
	default:
		out.fail(allPins, "the mode of pin_source is table, drawing or image, not "+strconv.Quote(src.Mode))
	}
	return out
}

// cell is a cell of a pin table: a word, or several numbers as in "4, 9".
type cell struct {
	text   string
	x0, x1 float64
}

func (c cell) middle() float64 { return (c.x0 + c.x1) / 2 }

func (p *page) cells(row int) []cell {
	var out []cell
	for _, i := range p.rows[row] {
		w := p.words[i]
		if n := len(out); n > 0 && strings.HasSuffix(out[n-1].text, ",") && w.x0-out[n-1].x1 < 12 {
			out[n-1].text += w.text
			out[n-1].x1 = w.x1
			continue
		}
		out = append(out, cell{w.text, w.x0, w.x1})
	}
	return out
}

// numbers says whether the cell lists pin numbers, or is the dash that stands for
// none.
func (c cell) numbers() bool {
	plain := units.Plain(c.text)
	return plain == "-" || len(plain) <= 9 && strings.ContainsAny(plain, "0123456789") && strings.Trim(plain, "0123456789,-") == ""
}

// has says whether a pin number is in the cell, also within a range as "4-7".
func (c cell) has(number string) bool {
	number = units.Plain(number)
	return slices.ContainsFunc(strings.FieldsFunc(units.Plain(c.text), func(r rune) bool { return strings.ContainsRune(",;/", r) }), func(t string) bool {
		from, to, ok := strings.Cut(t, "-")
		n, err := strconv.Atoi(number)
		a, wrongA := strconv.Atoi(from)
		b, wrongB := strconv.Atoi(to)
		return t == number || ok && err == nil && wrongA == nil && wrongB == nil && a <= n && n <= b
	})
}

// named says whether a text is the name of a pin, alone, with alternatives as in
// "TXD/IO1", or with the mark of a footnote.
func named(text, name string) bool {
	text, name = units.Plain(text), units.Plain(name)
	if name == "" {
		return false
	}
	return text == name || strings.TrimRightFunc(text, func(r rune) bool { return unicode.IsDigit(r) || r == '(' || r == ')' }) == name ||
		slices.Contains(strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune("/,()", r) }), name)
}

// near is how far apart, in points, things in one column of a table can stand.
const near = 12

// columns are a column with numbers and one with names, and the pins they show.
type columns struct {
	numbers, names float64
	pins           map[int]bool
}

// pinTable looks for the pins in the rows of a table. All of them have to stand in
// the same column of numbers, or a table for several packages could prove anything.
func (d *Document) pinTable(r *parts.Record, on string, out *pinMistakes) {
	open := map[int]bool{}
	names := map[string]bool{}
	for i, p := range r.Pins {
		open[i] = true
		names[units.Plain(p.Name)] = true
	}
	for _, number := range r.PinSource.Pages {
		p := d.pages[number-1]
		found, several := p.pinColumns(r)
		if r.PinSource.Column == "" && 2*several >= len(names) {
			out.fail(allPins, "the pin table on page "+strconv.Itoa(number)+" has one column of numbers for each package: name the heading of the right one in pin_source.column")
		}
		slices.SortStableFunc(found, func(a, b columns) int { return cmp.Compare(len(b.pins), len(a.pins)) })
		// Tables side by side have names of their own. Several packages share the names,
		// and then only one column of numbers counts.
		var used []float64
		for _, c := range found {
			if slices.ContainsFunc(used, func(x float64) bool { return math.Abs(x-c.names) < near }) {
				continue
			}
			used = append(used, c.names)
			for i := range c.pins {
				delete(open, i)
			}
		}
	}
	for i, p := range r.Pins {
		if open[i] {
			where := on
			if h := r.PinSource.Column; h != "" {
				where += ", column " + h
			}
			out.fail(p.Number, "the pin table does not show number "+p.Number+" in one row with the name "+p.Name+" ("+where+")")
		}
	}
}

// pinColumns finds the pins on a page, by the columns they stand in. several counts
// the rows with more than one number beside a name.
func (p *page) pinColumns(r *parts.Record) (found []columns, several int) {
	isName := func(c cell) bool {
		return slices.ContainsFunc(r.Pins, func(q parts.Pin) bool { return named(c.text, q.Name) })
	}
	heading, first := p.heading(r.PinSource.Column)
	for row := first; row < len(p.rows); row++ {
		cells := p.cells(row)
		if packages(cells, isName) {
			several++
		}
		for i, pin := range r.Pins {
			for j, number := range cells {
				if !number.has(pin.Number) || !heading(number.middle()) {
					continue
				}
				for k, name := range cells {
					fits := named(name.text, pin.Name)
					if k+1 < len(cells) && k+1 != j { // a name of two words
						fits = fits || units.Plain(name.text+cells[k+1].text) == units.Plain(pin.Name)
					}
					if k == j || !fits {
						continue
					}
					// Another number in between: this one belongs to something else.
					if r.PinSource.Column == "" && slices.ContainsFunc(cells[min(j, k)+1:max(j, k)], cell.numbers) {
						continue
					}
					at := slices.IndexFunc(found, func(c columns) bool {
						return math.Abs(c.numbers-number.middle()) < near && math.Abs(c.names-name.x0) < near
					})
					if at < 0 {
						at = len(found)
						found = append(found, columns{number.middle(), name.x0, map[int]bool{}})
					}
					found[at].pins[i] = true
				}
			}
		}
	}
	return found, several
}

// heading gives a test for standing below the heading of a column, and the first row
// under it. Everything does when there is none.
func (p *page) heading(text string) (below func(x float64) bool, first int) {
	places := p.find(text)
	for _, words := range places {
		if row := p.row[words[0]]; len(p.text(row)) < 120 {
			first = max(first, row+1)
		}
	}
	return func(x float64) bool {
		return len(places) == 0 || slices.ContainsFunc(places, func(words []int) bool {
			left, right := p.span(words)
			return x > left-aside && x < right+aside
		})
	}, first
}

// packages says whether two or more numbers stand beside a name. In a drawing the
// name of the opposite pin follows at once, which is something else.
func packages(cells []cell, isName func(cell) bool) bool {
	for i, c := range cells {
		if c.numbers() || !isName(c) {
			continue
		}
		for _, step := range []int{1, -1} {
			n, at := 0, i+step
			for ; at >= 0 && at < len(cells) && cells[at].numbers(); at += step {
				n++
			}
			if n >= 2 && (at < 0 || at >= len(cells) || !isName(cells[at])) {
				return true
			}
		}
	}
	return false
}

// How far a drawing can reach from its caption, in points.
const drawingHigh, drawingWide = 190, 170

// pinDrawing looks for the number beside every name in a drawing. side is 1 for a
// drawing above its caption and -1 for one below.
func (d *Document) pinDrawing(r *parts.Record, on string, side float64) pinMistakes {
	var out pinMistakes
	for _, pin := range r.Pins {
		found, other := false, ""
		for _, number := range r.PinSource.Pages {
			p := d.pages[number-1]
			captions := p.captions(r.PinSource.Caption)
			if r.PinSource.Caption != "" && captions == nil {
				out.fail(allPins, "the caption "+strconv.Quote(r.PinSource.Caption)+" is not on page "+strconv.Itoa(number))
				return out
			}
			inside := func(w word) bool {
				return captions == nil || slices.ContainsFunc(captions, func(c [2]float64) bool {
					up := (c[1] - w.cy()) * side
					return up > 0 && up < drawingHigh && math.Abs(w.cx()-c[0]) < drawingWide
				})
			}
			for i, w := range p.words {
				if !named(w.text, pin.Name) || !inside(w) {
					continue
				}
				if beside := p.beside(i, inside); units.Plain(beside) == units.Plain(pin.Number) {
					found = true
				} else if beside != "" {
					other = beside
				}
			}
		}
		switch {
		case found:
		case other != "":
			out.fail(pin.Number, "in the drawing the number beside "+pin.Name+" is "+other+", not "+pin.Number)
		default:
			out.fail(pin.Number, "the drawing does not show the name "+pin.Name+" with the number "+pin.Number+" ("+on+")")
		}
	}
	return out
}

// beside is the closest pin number at the height of a word.
func (p *page) beside(i int, inside func(word) bool) string {
	w, closest, out := p.words[i], math.Inf(1), ""
	for j, o := range p.words {
		number := len(o.text) <= 3 && strings.ContainsAny(o.text, "0123456789") && !strings.ContainsFunc(o.text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		if far := math.Abs(o.cx() - w.cx()); j != i && number && math.Abs(o.cy()-w.cy()) < 5 && inside(o) && far < closest {
			closest, out = far, o.text
		}
	}
	return out
}

// captions are the middles of the captions with a text, also where only their
// beginning is quoted.
func (p *page) captions(text string) [][2]float64 {
	var out [][2]float64
	for _, words := range p.find(text) {
		row := p.rows[p.row[words[0]]]
		first, last := slices.Index(row, words[0]), slices.Index(row, words[len(words)-1])
		last = max(first, last)
		for last+1 < len(row) && p.words[row[last+1]].x0-p.words[row[last]].x1 < 15 {
			last++
		}
		for first > 0 && p.words[row[first]].x0-p.words[row[first-1]].x1 < 15 {
			first--
		}
		out = append(out, [2]float64{(p.words[row[first]].x0 + p.words[row[last]].x1) / 2, p.words[words[0]].cy()})
	}
	return out
}
