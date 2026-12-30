package datasheet

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// Stage is what the report of Check is called.
const Stage = "datasheet"

// check proves a record with its datasheet.
type check struct {
	*parts.Record
	*verdict.Report
	doc *Document
	id  string
}

// Check proves a part record: first in itself, then line by line with its datasheet.
// doc is nil where that is not at hand; then only the parts of the library count, as
// they were proven before. id is what the record is called.
func Check(id string, r *parts.Record, doc *Document) *verdict.Report {
	out := &verdict.Report{Stage: Stage}
	r.Check(id, out)
	c := &check{r, out, doc, id}
	switch {
	case doc != nil:
		c.identity()
		c.pins()
		c.facts()
		c.requirements()
		c.notGiven()
		c.drawing()
	case parts.Library()[id] == r:
		c.Add(verdict.Note, "P-DOC", c.at("datasheet"), "every number of this record was proven with %s, SHA-256 %s", r.Datasheet, r.Checksum)
	default:
		c.Add(verdict.Gap, "P-DOC", c.at("datasheet"), "the datasheet is not at hand, so nothing in this record is proven: name the PDF of the manufacturer in datasheet")
	}
	return out
}

// at is a place in the record.
func (c *check) at(place string) string { return c.id + ":" + place }

// cited proves a text or a number, and reports what is wrong with it.
func (c *check) cited(rule, place string, s parts.Source, claims ...*claim) proof {
	all := proof{grade: said}
	if claims == nil {
		claims = []*claim{nil}
	}
	for _, claim := range claims {
		p := c.doc.prove(c.MPN, s, claim)
		for _, wrong := range p.wrong {
			if !slices.Contains(all.wrong, wrong) {
				c.Fault(rule, c.at(place), "%s", wrong)
				all.wrong = append(all.wrong, wrong)
			}
		}
		for _, note := range p.notes {
			c.Add(verdict.Note, rule, c.at(place), "%s", note)
		}
		all.grade, all.row = min(all.grade, p.grade), p.row
	}
	return all
}

// words a page has to have, all together, to be more than a scanned picture.
const fewWords = 30

// identity finds out whether this is the datasheet of this very part.
func (c *check) identity() {
	c.Judged++
	n := 0
	for _, p := range c.doc.pages {
		n += len(p.words)
	}
	if n < fewWords {
		c.Add(verdict.Look, "P-SCAN", c.at("datasheet"), "this PDF has no text, it is a scanned picture: every value has to be compared by a person")
	}
	if c.Checksum != "" && c.Checksum != c.doc.Checksum {
		c.Add(verdict.Note, "P-DOC", c.at("datasheet"), "this is another edition of the datasheet than the one the record was proven with before")
	}
	if slices.ContainsFunc(c.doc.pages, func(p *page) bool { return len(p.find(c.MPN)) > 0 }) {
		return
	}
	if c.Ordering == nil {
		c.Fault("P-MPN", c.at("mpn"), "the order code %s is not in this datasheet: it is the wrong document or the wrong code, or ordering has to quote how the code is built", c.MPN)
		return
	}
	if p := c.cited("P-MPN", "ordering", *c.Ordering); len(p.wrong) > 0 {
		return
	}
	// The quote has to show the beginning of the code: four characters at least.
	code, quote := units.Plain(c.MPN), units.Plain(c.Ordering.Quote)
	if begins := code[:min(len(code), 4)]; !strings.Contains(quote, begins) {
		c.Fault("P-MPN", c.at("ordering"), "the quote does not show the beginning of %s", c.MPN)
	} else {
		c.Add(verdict.Look, "P-MPN", c.at("mpn"), "the order code %s is put together from a table and not printed as a whole: compare it before buying", c.MPN)
	}
}

func (c *check) pins() {
	for _, wrong := range c.doc.provePins(c.Record) {
		c.Fault("P-PINOUT", c.at(wrong.at), "%s", wrong.text)
	}
	c.Judged += len(c.Pins)
	if c.PinSource.Mode == "image" {
		c.Add(verdict.Look, "P-PINOUT", c.at(allPins), "the pins were read from a picture (%s): compare them", c.PinSource.Image)
	}
}

func (c *check) facts() {
	var own []string
	for _, name := range []string{c.Package.Name, c.Package.Standard, c.Description} {
		own = append(own, packagesIn(name)...)
	}
	volts := 0.0
	if out := slices.IndexFunc(c.Pins, func(p parts.Pin) bool { return p.Type == parts.PowerOut }); out >= 0 && c.Kind == "ldo" {
		volts, _ = c.Value(&c.Pins[out], "v_out_nom", 0)
	}
	for _, key := range slices.Sorted(maps.Keys(c.Facts)) {
		f := c.Facts[key]
		_, name, _ := parts.SplitFact(key)
		quantity, known := parts.Quantities[name]
		if unit, ok := units.ParseUnit(f.Unit); !known || !ok || !parts.Fits(name, unit) {
			continue // the record's own check has told so
		}
		c.Judged++
		p := c.cited("P-FACT", key, f.Cite, &claim{f.Value, f.Unit, quantity.Section, quantity.Column})
		if other := otherPackage(p.row, own); other != "" && f.Cite.Column == "" {
			c.Fault("P-VARIANT", c.at(key), "%s", other)
		}
		if condition, found := excludes(p.row, volts); found && volts > 0 && name != "v_out_nom" {
			c.Fault("P-VARIANT", c.at(key), "this row holds for %q, this part gives %v V", condition, volts)
		}
		switch {
		case len(p.wrong) > 0:
		case p.grade == pictured:
			c.Add(verdict.Look, "P-FACT", c.at(key), "%v %s was read from a picture (%s): compare it", f.Value, f.Unit, f.Cite.Image)
		case p.grade == bare:
			c.Add(verdict.Warning, "P-FACT", c.at(key), "the quote %q has the number but not what it means: quote the whole row, or add its name as label", f.Cite.Quote)
		}
	}
}

func (c *check) requirements() {
	for _, q := range c.Requires {
		place := "requires." + q.What + "." + q.Pin
		var claims []*claim
		for _, limit := range []string{q.Min, q.Max} {
			if size, ok := q.Size(limit); ok {
				claims = append(claims, written(q, limit, size))
			}
		}
		if p := c.cited("P-REQ", place, q.Cite, claims...); len(p.wrong) == 0 && p.grade == pictured {
			c.Add(verdict.Look, "P-REQ", c.at(place), "this was read from a picture (%s): compare it", q.Cite.Image)
		}
	}
}

// written is the limit of a requirement as the record has it: "10kΩ" is 10 and kΩ.
func written(q parts.Requirement, limit string, size float64) *claim {
	unit := strings.TrimLeft(limit, "0123456789. ")
	value, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(limit, unit)), 64)
	base := "F"
	if q.What != "capacitor" {
		if base = "Ω"; !strings.HasSuffix(unit, "Ω") && !strings.HasSuffix(unit, "hm") {
			unit += base
		}
	}
	if _, ok := units.ParseUnit(unit); !ok || err != nil { // the short form, "4k7"
		return &claim{value: size, unit: base}
	}
	return &claim{value: value, unit: unit}
}

func (c *check) notGiven() {
	for _, key := range slices.Sorted(maps.Keys(c.NotGiven)) {
		source := c.NotGiven[key]
		scope, what, _ := parts.SplitFact(key)
		if p := c.cited("P-NONE", key, source); len(p.wrong) > 0 {
			continue
		}
		if what == "capacitor" {
			c.Add(verdict.Look, "P-NONE", c.at(key), "the record says that the datasheet asks for no capacitor here: compare it")
		}
		if what != "v_abs_max" {
			continue
		}
		// This must not become the easy way out: a number in the table refutes it.
		pin := slices.IndexFunc(c.Pins, func(p parts.Pin) bool { return p.Name == scope || p.Domain == scope })
		if pin >= 0 {
			if operating, ok := c.Value(&c.Pins[pin], "v_max", 0); ok {
				if at, row, found := c.doc.damageLimit(scope, operating); found {
					c.Fault("P-NONE", c.at(key), "the datasheet does give a limit on page %d: %q", at.page, row)
					continue
				}
			}
		}
		c.Add(verdict.Look, "P-NONE", c.at(key), "the datasheet gives no fixed limit for damage (%q), so the highest operating voltage counts as one: compare it", source.Quote)
	}
}

// drawing proves the dimensions of the package.
func (c *check) drawing() {
	k := &c.Package
	if p := c.cited("P-DIM", "package.units", k.Units); len(p.wrong) == 0 && k.Units.Image == "" {
		if plain := units.Plain(k.Units.Quote); !strings.Contains(plain, "mm") && !strings.Contains(plain, "millimet") {
			c.Fault("P-DIM", c.at("package.units"), "the quote does not say that the drawing is in mm")
		}
	}
	if k.Numbering != nil {
		c.cited("P-MIRROR", "package.numbering", *k.Numbering)
	}
	var seen, bareOnes []string
	unproven := k.Unproven()
	for _, name := range slices.Sorted(maps.Keys(k.Dims)) {
		c.Judged++
		var claims []*claim
		for _, v := range k.Dims[name].Values() {
			claims = append(claims, &claim{value: v, unit: "mm", section: parts.Drawing})
		}
		if claims == nil {
			continue // the record's own check has told so
		}
		switch p := c.cited("P-DIM", name, k.Dims[name].Cite, claims...); {
		case p.grade == pictured:
			seen = append(seen, name)
		case p.grade == bare && slices.Contains(unproven, name):
			bareOnes = append(bareOnes, name)
		}
	}
	if seen != nil {
		c.Add(verdict.Look, "P-DIM", c.at("package"), "read from a picture: %s; compare them with the drawing", strings.Join(seen, ", "))
	}
	if bareOnes != nil {
		c.Add(verdict.Look, "P-DIM", c.at("package"), "nothing confirms the dimensions %s: add sums that hold on the drawing to package.checks, give both land and ipc, or compare them with the drawing", strings.Join(bareOnes, ", "))
	}
}
