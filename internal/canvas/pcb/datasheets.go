package pcb

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/datasheet"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/look"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/source"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// own lists the parts a canvas has records of, by name.
func own(files canvas.Files) []string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if id, ok := strings.CutSuffix(name, source.PartFile); ok {
			out = append(out, id)
		}
	}
	return out
}

// document reads the datasheet a record names.
func (m *Module) document(ctx context.Context, userID int64, r *parts.Record) (*datasheet.Document, []byte, error) {
	switch {
	case r.Datasheet == "":
		return nil, nil, fmt.Errorf("the record names no datasheet: save the PDF of the manufacturer in the workspace and put its path in datasheet")
	case strings.Contains(r.Datasheet, "://"):
		return nil, nil, fmt.Errorf("the datasheet %s is an address: save the PDF in the workspace first and use its path", r.Datasheet)
	}
	pdf, err := m.files.Read(ctx, userID, r.Datasheet)
	if err != nil {
		return nil, nil, fmt.Errorf("the datasheet %s could not be read (%w): save the PDF of the manufacturer in the workspace and put its path in datasheet", r.Datasheet, err)
	}
	doc, err := m.datasheets.Open(ctx, pdf)
	return doc, pdf, err
}

// partFacts is what the agent learns about a record of its own.
type partFacts struct {
	Part    string   `json:"part"`
	Pages   int      `json:"pages,omitempty"`
	Missing []string `json:"missing,omitempty"`
}

// evidence proves the records of a board, its own and those it takes from the library.
func (m *Module) evidence(ctx context.Context, src canvas.Source, used []string) (*verdict.Report, []partFacts, error) {
	all, known := &verdict.Report{Stage: datasheet.Stage}, []partFacts{}
	mine := own(src.Files)
	for _, id := range slices.Compact(slices.Sorted(slices.Values(append(used, mine...)))) {
		record, err := source.Part(src.Files, id)
		if err != nil {
			return nil, nil, &canvas.SourceError{Message: err.Error()}
		}
		var doc *datasheet.Document
		if slices.Contains(mine, id) {
			fact := partFacts{Part: id, Missing: record.Missing()}
			if doc, _, err = m.document(ctx, src.UserID, record); err != nil {
				all.Add(verdict.Gap, "P-DOC", id+":datasheet", "nothing in this record is proven: %v", err)
				record.Check(id, all)
				known = append(known, fact)
				continue
			}
			fact.Pages = doc.Pages()
			known = append(known, fact)
		}
		report := datasheet.Check(id, record, doc)
		all.Judged += report.Judged
		all.Findings = append(all.Findings, report.Findings...)
	}
	return all, known, nil
}

// recordView asks for a page of a datasheet, for the rows with some words, or, with
// nothing else, for the rows that probably fill the gaps of the record. Pads draws what
// follows from the record.
type recordView struct {
	Record string    `json:"record"`
	Page   int       `json:"page"`
	Area   []float64 `json:"area"`
	Find   string    `json:"find"`
	Pads   bool      `json:"pads"`
}

// recordFacts is the text to a picture of a page.
type recordFacts struct {
	Part  string          `json:"part"`
	Pages int             `json:"pages"`
	Page  int             `json:"page"`
	Text  string          `json:"text,omitempty"`
	Found []datasheet.Hit `json:"found,omitempty"`
	// Missing is what the record lacks, with the rows it probably stands in.
	Missing []datasheet.Gap `json:"missing,omitempty"`
}

// page shows a page of a datasheet.
func (m *Module) page(ctx context.Context, src canvas.Source, view recordView) (*canvas.Picture, error) {
	record, err := source.Part(src.Files, view.Record)
	if err != nil {
		return nil, err
	}
	if view.Pads {
		footprint, err := record.Package.Footprint()
		if err != nil {
			return nil, fmt.Errorf("the pads of %s: %w", view.Record, err)
		}
		picture, err := look.Pads(view.Record, footprint)
		return &canvas.Picture{PNG: picture}, err
	}
	if !slices.Contains(own(src.Files), view.Record) {
		return nil, fmt.Errorf("%s is from the library, its datasheet is at %s", view.Record, record.Datasheet)
	}
	doc, pdf, err := m.document(ctx, src.UserID, record)
	if err != nil {
		return nil, err
	}
	facts := recordFacts{Part: view.Record, Pages: doc.Pages(), Page: max(1, view.Page)}
	switch {
	case view.Find != "":
		if facts.Found = doc.Find(view.Find); len(facts.Found) == 0 {
			return nil, fmt.Errorf("no row of this datasheet has any of the words %q", view.Find)
		}
		facts.Page = facts.Found[0].Page
	case view.Page != 0:
		if facts.Text, err = doc.Page(view.Page); err != nil {
			return nil, err
		}
	default:
		facts.Missing = datasheet.Missing(record, doc)
	}
	var area datasheet.Part
	switch len(view.Area) {
	case 0:
	case 4:
		area = datasheet.Part{Left: view.Area[0], Top: view.Area[1], Right: view.Area[2], Bottom: view.Area[3]}
	default:
		return nil, fmt.Errorf("area is [left, top, right, bottom], each between 0 and 1")
	}
	picture, err := m.datasheets.Picture(ctx, pdf, facts.Page, area)
	return &canvas.Picture{PNG: picture, Facts: facts}, err
}

var datasheetField = regexp.MustCompile(`("datasheet"\s*:\s*)("(?:[^"\\]|\\.)*")`)

// Adopt copies the datasheets that records name in the workspace, so that what was
// proven once stays proven.
func (m *Module) Adopt(ctx context.Context, userID int64, files canvas.Files) canvas.Files {
	out := maps.Clone(files)
	for _, id := range own(files) {
		name := id + source.PartFile
		out[name] = datasheetField.ReplaceAllStringFunc(files[name], func(field string) string {
			piece, reference := datasheetField.FindStringSubmatch(field), ""
			if json.Unmarshal([]byte(piece[2]), &reference) != nil || reference == "" || strings.Contains(reference, "://") {
				return field
			}
			kept, err := m.files.Keep(ctx, userID, reference)
			if err != nil {
				return field // Build says what is wrong with it
			}
			return piece[1] + strconv.Quote(kept)
		})
	}
	return out
}
