// Package datasheet reads the PDFs of manufacturers, and proves part records with
// them: a value counts only if it stands where the record says.
package datasheet

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image/png"
	"slices"
	"strings"
	"sync"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

const (
	maxBytes = 40 << 20
	maxPages = 600
	keep     = 8 // documents whose text stays in memory
)

// Reader reads PDFs. It is safe for concurrent use.
type Reader struct {
	engine *engine
	mu     sync.Mutex
	recent []*Document // the last one used at the end
}

// New makes a reader. What it needs starts with the first PDF, in about 1.5 seconds.
func New() *Reader { return &Reader{engine: &engine{}} }

// Document is the text of a PDF.
type Document struct {
	Checksum string // SHA-256 of the file
	pages    []*page
}

// Open reads the text of a PDF.
func (r *Reader) Open(ctx context.Context, pdf []byte) (*Document, error) {
	if err := usable(pdf); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(pdf)
	checksum := hex.EncodeToString(sum[:])
	if d := r.recall(checksum); d != nil {
		return d, nil
	}
	d := &Document{Checksum: checksum}
	err := r.engine.open(ctx, pdf, func(reader pdfium.Pdfium, document references.FPDF_DOCUMENT) error {
		count, err := reader.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: document})
		if err != nil {
			return err
		}
		if count.PageCount > maxPages {
			return fmt.Errorf("this PDF has %d pages, more than the %d a datasheet can have: use the datasheet, not the manual or the catalog", count.PageCount, maxPages)
		}
		for i := range count.PageCount {
			chars, err := glyphs(reader, document, i)
			if err != nil {
				return fmt.Errorf("page %d of this PDF cannot be read: %w", i+1, err)
			}
			d.pages = append(d.pages, newPage(words(chars)))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	r.remember(d)
	return d, nil
}

// usable says what is wrong with a file that is no PDF to read.
func usable(pdf []byte) error {
	switch {
	case len(pdf) > maxBytes:
		return fmt.Errorf("this file has %d MB, more than the %d MB a datasheet can have", len(pdf)>>20, maxBytes>>20)
	case !bytes.Contains(pdf[:min(len(pdf), 1024)], []byte("%PDF-")):
		return errors.New("this file is no PDF; a link sometimes leads to a web page instead of the datasheet")
	}
	return nil
}

func (r *Reader) recall(checksum string) *Document {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.IndexFunc(r.recent, func(d *Document) bool { return d.Checksum == checksum })
	if i < 0 {
		return nil
	}
	d := r.recent[i]
	r.recent = append(slices.Delete(r.recent, i, i+1), d)
	return d
}

func (r *Reader) remember(d *Document) {
	r.mu.Lock()
	defer r.mu.Unlock()
	same := func(o *Document) bool { return o.Checksum == d.Checksum } // read twice at once
	r.recent = append(slices.DeleteFunc(r.recent, same), d)
	if len(r.recent) > keep {
		r.recent = slices.Delete(r.recent, 0, 1)
	}
}

// Part is a piece of a page, as shares from 0 to 1 of its width and height, from
// the upper left. The zero value is the whole page.
type Part struct{ Left, Top, Right, Bottom float64 }

// The size a picture of a page fits in, in pixels: large enough to read the numbers
// of a drawing.
const pictureWidth, pictureHeight = 1400, 2000

// Picture draws a page as a PNG. The first page is 1.
func (r *Reader) Picture(ctx context.Context, pdf []byte, number int, part Part) ([]byte, error) {
	if err := usable(pdf); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	err := r.engine.open(ctx, pdf, func(reader pdfium.Pdfium, document references.FPDF_DOCUMENT) error {
		count, err := reader.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: document})
		if err != nil {
			return err
		}
		if number < 1 || number > count.PageCount {
			return noPage(number, count.PageCount)
		}
		wanted := &requests.RenderPageInPixels{Page: requests.Page{ByIndex: &requests.PageByIndex{Document: document, Index: number - 1}}, Width: pictureWidth, Height: pictureHeight}
		if part != (Part{}) {
			size, err := reader.FPDF_GetPageSizeByIndex(&requests.FPDF_GetPageSizeByIndex{Document: document, Index: number - 1})
			if err != nil {
				return err
			}
			w, h := part.Right-part.Left, part.Bottom-part.Top
			if part.Left < 0 || part.Top < 0 || part.Right > 1 || part.Bottom > 1 || w < 0.01 || h < 0.01 {
				return errors.New("a part of a page goes from its left and top to its right and bottom, each between 0 and 1")
			}
			wanted.Crop = &requests.RenderPageCrop{X: part.Left * size.Width, Y: part.Top * size.Height, Width: w * size.Width, Height: h * size.Height}
		}
		drawn, err := reader.RenderPageInPixels(wanted)
		if err != nil {
			return fmt.Errorf("page %d of this PDF cannot be drawn: %w", number, err)
		}
		defer drawn.Cleanup()
		return (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&out, drawn.Result.RenderedImage)
	})
	if err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func noPage(number, pages int) error {
	return fmt.Errorf("there is no page %d: the datasheet has %d", number, pages)
}

// Pages is the number of pages.
func (d *Document) Pages() int { return len(d.pages) }

// Page is the text of a page, row by row. " | " stands between the columns of a
// table. The first page is 1.
func (d *Document) Page(number int) (string, error) {
	if number < 1 || number > len(d.pages) {
		return "", noPage(number, len(d.pages))
	}
	p := d.pages[number-1]
	var out strings.Builder
	for i := range p.rows {
		out.WriteString(p.text(i))
		out.WriteByte('\n')
	}
	return out.String(), nil
}

// Hit is a row that has some of the words looked for.
type Hit struct {
	Page int    `json:"page"`
	Text string `json:"text"`
}

const hits = 20

// Find lists the rows that fit the words best.
func (d *Document) Find(wanted string) []Hit {
	found := d.search(wanted)
	return found[:min(len(found), hits)]
}

// search ranks all rows with at least one of the words.
func (d *Document) search(wanted string) []Hit {
	var terms []string
	for _, term := range strings.Fields(wanted) {
		if t := units.Plain(term); t != "" {
			terms = append(terms, t)
		}
	}
	type ranked struct {
		Hit
		score float64
	}
	var found []ranked
	for i, p := range d.pages {
		for row := range p.rows {
			text := p.text(row)
			if score := fit(text, terms); score > 0 {
				found = append(found, ranked{Hit{i + 1, text}, score})
			}
		}
	}
	slices.SortStableFunc(found, func(a, b ranked) int { return cmp.Compare(b.score, a.score) })
	out := make([]Hit, len(found))
	for i, f := range found {
		out[i] = f.Hit
	}
	return out
}

// fit says how well a row fits: a word that stands alone counts more than one inside
// of another, a row with numbers more than one without, a table of contents less.
func fit(text string, terms []string) float64 {
	plain, score := units.Plain(text), 0.0
	var alone []string
	for _, w := range strings.Fields(text) {
		alone = append(alone, units.Plain(w))
	}
	for _, t := range terms {
		if slices.Contains(alone, t) {
			score += 1.5
		} else if strings.Contains(plain, t) {
			score++
		}
	}
	switch {
	case score == 0:
		return 0
	case contents(text):
		score -= 0.8
	}
	if strings.ContainsAny(text, "0123456789") {
		score += 0.2
	}
	return score
}

// contents says whether a row belongs to a table of contents.
func contents(text string) bool {
	return strings.Contains(text, "....") || strings.Contains(text, ". . .")
}
