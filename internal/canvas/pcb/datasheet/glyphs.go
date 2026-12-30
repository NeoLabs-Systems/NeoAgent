package datasheet

import (
	"math"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
)

// glyph is a character on the page. y runs down; the origin is where its baseline
// starts, and size is the height of the font.
type glyph struct {
	text       string
	x, y       float64
	end        float64 // where the next one would start, for upright text
	size       float64
	angle, seq int
}

// glyphs reads the characters of a page.
func glyphs(reader pdfium.Pdfium, document references.FPDF_DOCUMENT, index int) ([]glyph, error) {
	loaded, err := reader.FPDF_LoadPage(&requests.FPDF_LoadPage{Document: document, Index: index})
	if err != nil {
		return nil, err
	}
	page := requests.Page{ByReference: &loaded.Page}
	defer reader.FPDF_ClosePage(&requests.FPDF_ClosePage{Page: loaded.Page})
	rotation, err := reader.FPDFPage_GetRotation(&requests.FPDFPage_GetRotation{Page: page})
	if err != nil {
		return nil, err
	}
	open, err := reader.FPDFText_LoadPage(&requests.FPDFText_LoadPage{Page: page})
	if err != nil {
		return nil, err
	}
	text := open.TextPage
	defer reader.FPDFText_ClosePage(&requests.FPDFText_ClosePage{TextPage: text})
	count, err := reader.FPDFText_CountChars(&requests.FPDFText_CountChars{TextPage: text})
	if err != nil {
		return nil, err
	}
	out := make([]glyph, 0, count.Count)
	turn := turned(int(rotation.PageRotation))
	for i := range count.Count {
		char, err := reader.FPDFText_GetUnicode(&requests.FPDFText_GetUnicode{TextPage: text, Index: i})
		if err != nil {
			return nil, err
		}
		if made, err := reader.FPDFText_IsGenerated(&requests.FPDFText_IsGenerated{TextPage: text, Index: i}); err != nil || made.IsGenerated {
			continue // spaces and line ends PDFium thinks of have no place
		}
		origin, err := reader.FPDFText_GetCharOrigin(&requests.FPDFText_GetCharOrigin{TextPage: text, Index: i})
		if err != nil {
			continue
		}
		box, err := reader.FPDFText_GetLooseCharBox(&requests.FPDFText_GetLooseCharBox{TextPage: text, Index: i})
		if err != nil {
			continue
		}
		font, err := reader.FPDFText_GetFontSize(&requests.FPDFText_GetFontSize{TextPage: text, Index: i})
		if err != nil {
			continue
		}
		matrix, err := reader.FPDFText_GetMatrix(&requests.FPDFText_GetMatrix{TextPage: text, Index: i})
		if err != nil {
			continue
		}
		m := matrix.Matrix
		g := glyph{text: spelled(rune(char.Unicode)), size: font.FontSize * math.Hypot(float64(m.C), float64(m.D)), seq: len(out)}
		if g.size < 0.5 {
			continue
		}
		g.x, g.y = turn(origin.X, origin.Y)
		dx, dy := turn(float64(m.A), float64(m.B))
		g.angle = int(math.Round(math.Atan2(dy, dx) * 180 / math.Pi))
		ax, _ := turn(float64(box.Rect.Left), float64(box.Rect.Bottom))
		bx, _ := turn(float64(box.Rect.Right), float64(box.Rect.Top))
		g.end = max(ax, bx)
		out = append(out, g)
	}
	return out, nil
}

// turned gives the way a page is shown: PDF counts y up, and a page can be turned
// clockwise by quarters.
func turned(quarters int) func(x, y float64) (float64, float64) {
	switch quarters {
	case 1:
		return func(x, y float64) (float64, float64) { return y, x }
	case 2:
		return func(x, y float64) (float64, float64) { return -x, y }
	case 3:
		return func(x, y float64) (float64, float64) { return -y, -x }
	}
	return func(x, y float64) (float64, float64) { return x, -y }
}

// spelled is a character as text. PDFium says 0 for one without a meaning and 2 for
// a hyphen at the end of a line.
func spelled(char rune) string {
	switch char {
	case 0:
		return "\ufffd"
	case 2:
		return "-"
	}
	return string(char)
}
