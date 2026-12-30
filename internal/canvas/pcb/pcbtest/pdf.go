package pcbtest

import (
	"bytes"
	"fmt"
	"strings"
)

// PDF writes small PDFs: text in Helvetica at places in points, y down.
type PDF struct {
	pages []*strings.Builder
}

const sheetWidth, sheetHeight = 595, 842

// lessEqual is a code WinAnsi leaves free; the font gives it this sign.
const lessEqual = 0x81

// Page begins a new page; what follows goes there.
func (s *PDF) Page() *PDF {
	s.pages = append(s.pages, &strings.Builder{})
	return s
}

// Put writes a text at a place.
func (s *PDF) Put(x, y float64, text string) *PDF { return s.Sized(x, y, 9, text) }

// Sized writes a text of a size in points; Put takes 9.
func (s *PDF) Sized(x, y, size float64, text string) *PDF {
	return s.matrix(1, 0, 0, 1, x, y, size, text)
}

// Up writes a text that runs upwards, as at the side of a drawing.
func (s *PDF) Up(x, y float64, text string) *PDF { return s.matrix(0, 1, -1, 0, x, y, 9, text) }

func (s *PDF) matrix(a, b, c, d, x, y, size float64, text string) *PDF {
	var plain bytes.Buffer
	for _, r := range text {
		switch r {
		case '–':
			plain.WriteByte(0x96)
		case '≤':
			plain.WriteByte(lessEqual)
		case '(', ')', '\\':
			plain.WriteByte('\\')
			plain.WriteByte(byte(r))
		default:
			plain.WriteByte(byte(r)) // the other characters in use are the same in WinAnsi
		}
	}
	fmt.Fprintf(s.pages[len(s.pages)-1], "BT /F1 %g Tf %g %g %g %g %g %g Tm (%s) Tj ET\n", size, a, b, c, d, x, sheetHeight-y, plain.String())
	return s
}

// Row writes the cells of a table at the given columns.
func (s *PDF) Row(y float64, columns []float64, cells ...string) *PDF {
	for i, cell := range cells {
		if cell != "" {
			s.Put(columns[i], y, cell)
		}
	}
	return s
}

// Bytes is the finished file.
func (s *PDF) Bytes() []byte {
	var out bytes.Buffer
	var offsets []int
	object := func(body string) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}
	out.WriteString("%PDF-1.4\n")
	kids := make([]string, len(s.pages))
	for i := range s.pages {
		kids[i] = fmt.Sprintf("%d 0 R", 4+2*i)
	}
	object("<< /Type /Catalog /Pages 2 0 R >>")
	object(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(kids)))
	object(fmt.Sprintf("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding << /Type /Encoding /BaseEncoding /WinAnsiEncoding /Differences [%d /lessequal] >> >>", lessEqual))
	for i, p := range s.pages {
		object(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %d %d] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>", sheetWidth, sheetHeight, 5+2*i))
		object(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", p.Len(), p.String()))
	}
	start := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, at := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", at)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, start)
	return out.Bytes()
}
