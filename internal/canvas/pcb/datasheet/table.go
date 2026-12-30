package datasheet

import (
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

// title is what kind of table a heading stands above.
type title int

const (
	noTitle     title = iota
	damageTitle       // absolute maximum ratings
	otherTitle        // operating conditions, characteristics, thermal data
)

var (
	damageWords = []string{"absolutemaximum", "maximumratings"}
	otherWords  = []string{"recommendedoperating", "operatingconditions", "operatingratings", "recommendedpowersupply", "thermalinformation", "thermalresistance",
		"thermalcharacteristic", "thermaldata", "electricalcharacteristic", "dccharacteristic", "electricalspecification"}
	// A sentence that only mentions a table is no heading.
	mentions = []string{"beyond", "exceed", "outside", "within", "listedunder", "referto", "seethe", "stresses", "maycause"}
)

func containsAny(s string, words []string) bool {
	return slices.ContainsFunc(words, func(w string) bool { return strings.Contains(s, w) })
}

func titleOf(row string) title {
	plain := units.Plain(row)
	switch {
	case len(plain) > 95 || contents(row) || containsAny(plain, mentions):
		return noTitle
	case containsAny(plain, damageWords):
		return damageTitle
	case slices.ContainsFunc(units.In(row), func(u units.Unit) bool { return u.Of == units.PerWatt }):
		return noTitle // a thermal resistance as a row of another table
	case containsAny(plain, otherWords):
		return otherTitle
	}
	return noTitle
}

// place is a row in a document; page counts from 1.
type place struct{ page, row int }

// above finds the heading of the table a row belongs to: the closest one above, up
// to three pages back.
func (d *Document) above(at place) (title, place) {
	for number := at.page; number > 0 && number >= at.page-3; number-- {
		p := d.pages[number-1]
		row := len(p.rows) - 1
		if number == at.page {
			row = at.row
		}
		for ; row >= 0; row-- {
			if t := titleOf(p.text(row)); t != noTitle {
				return t, place{number, row}
			}
		}
	}
	return noTitle, place{}
}

// damageLimit finds a row in the table of absolute maximum ratings that gives a
// fixed voltage above the operating one for a supply.
func (d *Document) damageLimit(supply string, operating float64) (at place, text string, found bool) {
	name := units.Plain(supply)
	for i, p := range d.pages {
		for row, words := range p.rows {
			text := p.text(row)
			plain := units.Plain(text)
			if !slices.ContainsFunc(words, func(w int) bool { return units.Plain(p.words[w].text) == name }) &&
				!strings.Contains(plain, "supplyvoltage") && !strings.Contains(plain, "inputvoltage") {
				continue
			}
			if !slices.ContainsFunc(units.In(text), func(u units.Unit) bool { return u.Of == units.Volt }) {
				continue
			}
			if !slices.ContainsFunc(units.Numbers(text), func(n units.Number) bool {
				v := n.Value
				if n.Unit.Of != units.None {
					v *= n.Unit.Scale
				}
				return (n.Unit.Of == units.None || n.Unit.Of == units.Volt) && v > operating+1e-9 && n.Value < 20*operating
			}) {
				continue
			}
			// The table ends somewhere: a row far below its heading belongs to something else.
			title, head := d.above(place{i + 1, row})
			far := head.page == i && row > 30 || head.page == i+1 && row-head.row > 30 || head.page < i
			if title == damageTitle && !far {
				return place{i + 1, row}, text, true
			}
		}
	}
	return place{}, "", false
}

// limitWords are the headings of the columns with limits.
var limitWords = map[string]parts.Column{"min": parts.Min, "minimum": parts.Min, "typ": parts.Typ, "typical": parts.Typ, "nom": parts.Typ, "nominal": parts.Typ, "max": parts.Max, "maximum": parts.Max}

// column says under which of Min, Typ and Max a word stands, empty if the table has
// no such headings.
func (p *page) column(w int) parts.Column {
	for row := p.row[w] - 1; row >= 0; row-- {
		type head struct {
			column parts.Column
			x      float64
		}
		var heads []head
		kinds := map[parts.Column]bool{}
		for _, i := range p.rows[row] {
			if column, ok := limitWords[strings.TrimRight(units.Plain(p.words[i].text), ".()123")]; ok {
				heads = append(heads, head{column, p.words[i].cx()})
				kinds[column] = true
			}
		}
		if len(kinds) < 2 {
			continue
		}
		space, far, best := math.Inf(1), math.Inf(1), parts.Column("")
		for i, h := range heads {
			if i > 0 {
				space = min(space, h.x-heads[i-1].x)
			}
			if d := math.Abs(h.x - p.words[w].cx()); d < far {
				far, best = d, h.column
			}
		}
		if far < 0.6*space {
			return best
		}
		return ""
	}
	return ""
}

// aside is how far beside its heading a value can stand, in points.
const aside = 9

// under says whether a word stands below a heading, and whether that is there at all.
func (p *page) under(w int, heading string) (below, found bool) {
	row, places := -1, p.find(heading)
	for _, h := range places {
		if r := p.row[h[0]]; r < p.row[w] {
			row = max(row, r)
		}
	}
	for _, h := range places {
		if left, right := p.span(h); p.row[h[0]] == row && p.words[w].cx() > left-aside && p.words[w].cx() < right+aside {
			below = true
		}
	}
	return below, row >= 0
}
