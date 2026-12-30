package datasheet

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

// grade is how well the text of a page carries a claim.
type grade int

const (
	pictured grade = iota // only visible in a picture
	bare                  // the number is there, but nothing says what it means
	said                  // number and meaning stand together
)

// claim is a number a record says stands somewhere.
type claim struct {
	value   float64
	unit    string
	section parts.Section
	column  parts.Column
}

// proof is what became of a claim.
type proof struct {
	grade grade
	wrong []string
	notes []string
	row   string // it stands in
}

func (p *proof) fail(format string, args ...any) {
	p.wrong = append(p.wrong, fmt.Sprintf(format, args...))
}

func (p *proof) note(format string, args ...any) {
	p.notes = append(p.notes, fmt.Sprintf(format, args...))
}

// prove looks a claim up at its place. With none, only the quote has to be there. mpn
// is the order code of the part.
func (d *Document) prove(mpn string, s parts.Source, c *claim) proof {
	out := proof{grade: said}
	if s.Page < 1 || s.Page > len(d.pages) {
		out.fail("%s", noPage(s.Page, len(d.pages)))
		return out
	}
	if s.Image != "" {
		out.grade = pictured
		if len(strings.TrimSpace(s.Image)) < 12 {
			out.fail("image needs a sentence that says what can be seen, and where on the page")
		}
		if s.Quote == "" {
			return out
		}
	}
	if strings.TrimSpace(s.Quote) == "" {
		out.fail("there is no quote: copy the row of the table from page %d", s.Page)
		return out
	}
	page := d.pages[s.Page-1]
	places := page.find(s.Quote)
	if len(places) == 0 {
		out.fail("%s", d.elsewhere(s))
		return out
	}
	// The quote can stand on the page several times; the best place counts.
	var best *proof
	for _, words := range places {
		q := quoted{d, page, s, words, page.row[words[0]]}
		if p := q.weigh(mpn, c); best == nil || len(p.wrong) < len(best.wrong) || len(p.wrong) == len(best.wrong) && p.grade > best.grade {
			best = &p
		}
	}
	return proof{min(out.grade, best.grade), append(out.wrong, best.wrong...), best.notes, best.row}
}

// elsewhere says where a quote stands that is not on its page.
func (d *Document) elsewhere(s parts.Source) string {
	var on []string
	for i, p := range d.pages {
		if len(on) < 5 && len(p.find(s.Quote)) > 0 {
			on = append(on, strconv.Itoa(i+1))
		}
	}
	if on == nil {
		return fmt.Sprintf("the quote %q is not in the datasheet: do not write from memory, copy the row from the text of page %d", s.Quote, s.Page)
	}
	return fmt.Sprintf("the quote %q is not on page %d, but on page %s", s.Quote, s.Page, strings.Join(on, ", "))
}

// quoted is one place where a quote stands.
type quoted struct {
	*Document
	page  *page
	src   parts.Source
	words []int
	row   int
}

func (q *quoted) weigh(mpn string, c *claim) proof {
	out := proof{grade: said, row: q.page.text(q.row)}
	text := q.page.say(q.words)
	means := meaningful(text)
	var labelled []units.Unit
	if label := strings.TrimSpace(q.src.Label); label != "" {
		if words := q.label(label); words == nil {
			out.fail("the label %q is not in the same table as the quote", label)
		} else {
			labelled = units.In(q.page.say(words))
			means = means || letters(label) >= 2
		}
	}
	if c == nil {
		return out
	}
	if q.src.Code != "" {
		q.spelled(mpn, c, &out)
		return out
	}
	if !means {
		out.grade = bare
	}
	q.value(c, text, labelled, &out)
	if c.section == parts.Damage || c.section == parts.Operating {
		title, at := q.above(place{q.src.Page, q.row})
		heading := ""
		if title != noTitle {
			heading = q.pages[at.page-1].text(at.row)
		}
		switch {
		case title == noTitle:
			out.note("no heading of a table was found above the quote")
		case title == damageTitle && c.section == parts.Operating:
			out.fail("this row belongs to %q on page %d: absolute maximum ratings are where damage begins, never operating values", heading, at.page)
		case title == otherTitle && c.section == parts.Damage:
			out.fail("this row belongs to %q on page %d, not to the absolute maximum ratings", heading, at.page)
		}
	}
	return out
}

// label finds the label in the same table: no other heading stands in between.
func (q *quoted) label(label string) []int {
	for _, words := range q.page.find(label) {
		from, to := q.page.row[words[0]], q.row
		if from > to {
			from, to = to, from
		}
		between := false
		for row := from + 1; row < to; row++ {
			between = between || titleOf(q.page.text(row)) != noTitle
		}
		if !between {
			return words
		}
	}
	return nil
}

func letters(s string) int {
	n := 0
	for _, c := range s {
		if unicode.IsLetter(c) {
			n++
		}
	}
	return n
}

// meaningful says whether a text has a word that is more than a unit or the name of
// a column.
func meaningful(text string) bool {
	return slices.ContainsFunc(strings.Fields(text), func(w string) bool {
		_, unit := units.ParseUnit(w)
		_, column := limitWords[units.Plain(w)]
		return letters(w) >= 2 && !unit && !column
	})
}

// value looks for the claimed number in the quote, and checks that it is the right
// one of its row.
func (q *quoted) value(c *claim, text string, labelled []units.Unit, out *proof) {
	unit, _ := units.ParseUnit(c.unit)
	w, unitless, lone := q.locate(c, unit, labelled)
	if w < 0 {
		if c.section == parts.Drawing && slices.Contains(tolerated(text), units.Short(c.value)) {
			return
		}
		var there []string
		for _, n := range units.Numbers(text) {
			there = append(there, strconv.FormatFloat(n.Value, 'f', -1, 64))
		}
		if there == nil {
			there = []string{"none"}
		}
		out.fail("%v %s is not in the quoted text, the numbers there are: %s", c.value, c.unit, strings.Join(there, ", "))
		return
	}
	column, heading := q.page.column(w), q.src.Column
	if heading != "" {
		if below, found := q.page.under(w, heading); !found {
			out.fail("the heading %q is not above the value on page %d", heading, q.src.Page)
		} else if !below {
			out.fail("%v %s does not stand below the heading %q", c.value, c.unit, heading)
		}
	}
	if c.section == parts.Drawing {
		return // the unit of a drawing stands once, and package.units shows it
	}
	if unitless && !q.unitNear(w, unit) {
		out.fail("no unit that fits %s stands by the value: extend the quote to the end of the row", c.unit)
	}
	if unit.Of == units.SupplyRatio && !strings.Contains(units.Plain(out.row), "v") {
		out.fail("a share of a supply needs the name of the supply in the quote")
	}
	if n := q.numbersInRow(w); lone && heading == "" && column == "" && n >= 2 {
		out.fail("the row has %d numbers and no headings Min, Typ or Max: name the heading above the right one in column", n)
	}
	switch {
	case c.column == "" || column == c.column:
	case column == "":
		out.note("nothing shows whether this is a minimum, typical or maximum value")
	default:
		out.fail("%v %s stands in the column %s, but this needs the one for %s", c.value, c.unit, column, c.column)
	}
}

// locate finds the word with the claimed value, -1 without one. unitless says that no
// unit was found for it, lone that none is written behind it.
func (q *quoted) locate(c *claim, unit units.Unit, labelled []units.Unit) (w int, unitless, lone bool) {
	// The unit of a row stands alone in its cell. One behind a condition, such as
	// "IOUT = 1mA", does not count.
	var loose []float64
	add := func(u units.Unit, ok bool) {
		if ok && u.Of == unit.Of && u.Of != units.None {
			loose = append(loose, u.Scale)
		}
	}
	for _, cell := range strings.Split(q.page.text(q.row), "|") {
		add(units.ParseUnit(strings.TrimSpace(cell)))
	}
	for _, u := range labelled {
		add(u, true)
	}
	target := c.value * unit.Scale
	fits := func(n units.Number) (ok, unitless bool) {
		switch {
		case n.Unit.Of == unit.Of && n.Unit.Of != units.None:
			return units.Close(n.Value*n.Unit.Scale, target), false
		case n.Unit.Of != units.None && c.section != parts.Drawing:
			return false, false
		case unit.Of == units.SupplyRatio:
			return units.Close(n.Value, c.value), false
		case loose != nil:
			return slices.ContainsFunc(loose, func(scale float64) bool { return units.Close(n.Value*scale, target) }), false
		}
		return units.Close(n.Value, c.value), true
	}
	for i, w := range q.words {
		// The unit can be the next word.
		me, next := q.page.words[w].text, ""
		if i+1 < len(q.words) {
			next = q.page.words[q.words[i+1]].text
		}
		for _, n := range units.Numbers(me + " " + next)[:len(units.Numbers(me))] {
			if ok, unitless := fits(n); ok {
				return w, unitless, n.Unit.Of == units.None
			}
		}
	}
	return -1, false, false
}

// unitNear says whether the unit stands a few rows away: in many tables it is written
// once for several rows.
func (q *quoted) unitNear(w int, unit units.Unit) bool {
	y := q.page.words[w].cy()
	return slices.ContainsFunc(q.page.words, func(o word) bool {
		u, ok := units.ParseUnit(o.text)
		return math.Abs(o.cy()-y) < 60 && ok && u == unit
	})
}

func (q *quoted) numbersInRow(w int) int {
	n := 0
	for _, i := range q.page.rows[q.page.row[w]] {
		if _, err := strconv.ParseFloat(q.page.words[i].text, 64); err == nil {
			n++
		}
	}
	return n
}

var tolerance = regexp.MustCompile(`([0-9]*\.?[0-9]+)\s*(?:mm)?\s*(?:±|\+/-)\s*([0-9]*\.?[0-9]+)`)

// tolerated are the limits of dimensions written as "3.5 ± 0.2".
func tolerated(text string) []string {
	var out []string
	for _, m := range tolerance.FindAllStringSubmatch(text, -1) {
		middle, _ := strconv.ParseFloat(m[1], 64)
		off, _ := strconv.ParseFloat(m[2], 64)
		out = append(out, units.Short(middle-off), units.Short(middle+off))
	}
	return out
}

var (
	meaning    = regexp.MustCompile(`([A-Za-z0-9.]{1,6})\s*=\s*([0-9.]+)\s*([munk]?[VA])\b`)
	codeWords  = []string{"voltage", "current", "value", "output"}
	forExample = []string{"example", "e.g", "suchas"}
)

// spelled checks a value that is read from the order code: the digits have to match,
// the code has to be a piece of the order code, and the quote has to explain it.
func (q *quoted) spelled(mpn string, c *claim, out *proof) {
	code, unit := q.src.Code, 1.0
	if u, ok := units.ParseUnit(c.unit); ok {
		unit = u.Scale
	}
	significant := func(s string) string {
		return strings.Trim(strings.Map(func(r rune) rune {
			if r < '0' || r > '9' {
				return -1
			}
			return r
		}, s), "0")
	}
	if digits := significant(code); digits == "" || digits != significant(strconv.FormatFloat(c.value, 'f', -1, 64)) {
		out.fail("the code %q does not spell %v %s", code, c.value, c.unit)
	}
	if !strings.Contains(units.Plain(mpn), units.Plain(code)) {
		out.fail("the order code %s does not contain %q", mpn, code)
	}
	quote := units.Plain(q.src.Quote)
	other := ""
	for _, m := range meaning.FindAllStringSubmatch(strings.ReplaceAll(q.src.Quote, "|", ""), -1) {
		value, _ := strconv.ParseFloat(strings.TrimRight(m[2], "."), 64)
		of, _ := units.ParseUnit(m[3])
		if units.Plain(m[1]) == units.Plain(code) && units.Close(value*of.Scale, c.value*unit) {
			out.note("%v %s was read from %q in the order code", c.value, c.unit, code)
			return
		}
		other = m[1]
	}
	switch {
	case other != "" && !containsAny(quote, forExample):
		out.fail("the quote explains the code %q, not %q = %v %s", other, code, c.value, c.unit)
	case !containsAny(quote, codeWords):
		out.fail("the quote does not explain what the code stands for")
	default:
		out.note("%v %s was read from %q in the order code", c.value, c.unit, code)
	}
}
