package parts

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"strconv"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// Package describes the body and the pads of a part by the dimensions of its
// drawing. Everything else is an expression over their names, such as "4*e" or
// "(H - L)/2"; D.min and D.max are the limits of a dimension.
type Package struct {
	Name string `json:"name"`
	// Standard is a common outline to compare with, such as "SOT-23-5".
	Standard string `json:"standard,omitempty"`
	// Units shows that the drawing is in millimetres.
	Units Source         `json:"units"`
	Dims  map[string]Dim `json:"dims"`
	// Checks are sums that hold on the drawing, such as "L = top + 8*e + bottom".
	// They prove that the dimensions were read right.
	Checks []string `json:"checks,omitempty"`
	Rows   *Rows    `json:"rows,omitempty"`
	// Body dimensions the pads can be computed from, after IPC-7351.
	IPC *IPC `json:"ipc,omitempty"`
	// Land is the pattern the datasheet recommends. It wins over IPC, and the two are
	// compared.
	Land  *Land      `json:"land,omitempty"`
	Extra []ExtraPad `json:"extra,omitempty"`
	// Body is the size of the body, and BodyAt its middle if that is not the origin.
	Body   [2]string  `json:"body"`
	BodyAt *[2]string `json:"body_at,omitempty"`
	// Numbering shows that the pins do not run counter-clockwise seen from above.
	Numbering *Source `json:"numbering,omitempty"`
	// Keepout are areas without copper, [x0, y0, x1, y1], as antennas need them.
	Keepout [][4]string `json:"keepout,omitempty"`
}

// Dim is a dimension of the drawing, in mm.
type Dim struct {
	Min  *float64 `json:"min,omitempty"`
	Nom  *float64 `json:"nom,omitempty"`
	Max  *float64 `json:"max,omitempty"`
	Cite Source   `json:"cite"`
}

// Values are the numbers of the drawing that are given.
func (d Dim) Values() []float64 {
	var out []float64
	for _, v := range []*float64{d.Min, d.Nom, d.Max} {
		if v != nil {
			out = append(out, *v)
		}
	}
	return out
}

func (d Dim) mid() float64 {
	switch {
	case d.Nom != nil:
		return *d.Nom
	case d.Min != nil && d.Max != nil:
		return (*d.Min + *d.Max) / 2
	case d.Min != nil:
		return *d.Min
	case d.Max != nil:
		return *d.Max
	}
	return math.NaN()
}

func (d Dim) low() float64 {
	if d.Min != nil {
		return *d.Min
	}
	return d.mid()
}

func (d Dim) high() float64 {
	if d.Max != nil {
		return *d.Max
	}
	return d.mid()
}

// Rows are the pin numbers at each side, counter-clockwise from the top left: left
// goes down, bottom to the right, right up, top to the left. null leaves a gap.
type Rows struct {
	Left   []*string `json:"left,omitempty"`
	Bottom []*string `json:"bottom,omitempty"`
	Right  []*string `json:"right,omitempty"`
	Top    []*string `json:"top,omitempty"`
	Pitch  string    `json:"pitch"`
	// Shift moves the left and right rows along y, the others along x.
	Shift *[2]string `json:"shift,omitempty"`
}

// IPC names the dimensions the pads follow from. Lead is "gullwing", "nolead",
// "flat" or "jlead"; SpanX and SpanY go from tip to tip.
type IPC struct {
	Lead  string `json:"lead"`
	SpanX string `json:"span_x,omitempty"`
	SpanY string `json:"span_y,omitempty"`
	Foot  string `json:"foot"`
	Width string `json:"width"`
}

// Land is a pattern of pads: the distance between the middles of the left and right
// row and of the bottom and top one, and the size of a pad along and across its lead.
type Land struct {
	CX     string `json:"cx,omitempty"`
	CY     string `json:"cy,omitempty"`
	Length string `json:"len"`
	Width  string `json:"wid"`
}

// ExtraPad is a pad outside of the rows. Pin is "A1+B12" when two pins share it.
type ExtraPad struct {
	Pin   string      `json:"pin"`
	At    [][2]string `json:"at"`
	Size  [2]string   `json:"size"`
	Form  string      `json:"shape,omitempty"` // rect, round or oval
	Drill *[2]string  `json:"drill,omitempty"`
	Bare  bool        `json:"npth,omitempty"` // a hole without copper
	// Paste is the share of the pad that gets solder paste.
	Paste *float64 `json:"paste,omitempty"`
}

// expression is a piece of arithmetic over the dimensions. It reads as Go does.
type expression struct {
	text string
	tree ast.Expr
}

func read(text string) (expression, error) {
	tree, err := parser.ParseExpr(text)
	if err != nil {
		return expression{}, fmt.Errorf("cannot read the expression %q", text)
	}
	return expression{text, tree}, nil
}

func (e expression) value(dims map[string]Dim) (float64, error) {
	dim := func(name string) (Dim, error) {
		d, ok := dims[name]
		if !ok {
			return d, fmt.Errorf("%q uses the dimension %s, which is not in dims", e.text, name)
		}
		return d, nil
	}
	var of func(n ast.Expr) (float64, error)
	of = func(n ast.Expr) (float64, error) {
		switch n := n.(type) {
		case *ast.BasicLit:
			return strconv.ParseFloat(n.Value, 64)
		case *ast.Ident:
			d, err := dim(n.Name)
			return d.mid(), err
		case *ast.SelectorExpr:
			if of, ok := n.X.(*ast.Ident); ok && (n.Sel.Name == "min" || n.Sel.Name == "max") {
				d, err := dim(of.Name)
				if n.Sel.Name == "min" {
					return d.low(), err
				}
				return d.high(), err
			}
		case *ast.ParenExpr:
			return of(n.X)
		case *ast.UnaryExpr:
			v, err := of(n.X)
			if n.Op == token.SUB {
				return -v, err
			}
		case *ast.BinaryExpr:
			a, err := of(n.X)
			b, wrong := of(n.Y)
			if err = errors.Join(err, wrong); err != nil {
				return 0, err
			}
			switch n.Op {
			case token.ADD:
				return a + b, nil
			case token.SUB:
				return a - b, nil
			case token.MUL:
				return a * b, nil
			case token.QUO:
				return a / b, nil
			}
		}
		return 0, fmt.Errorf("cannot work out %q: only + - * / ( ), numbers and dimensions", e.text)
	}
	v, err := of(e.tree)
	if err == nil && (math.IsNaN(v) || math.IsInf(v, 0)) {
		err = fmt.Errorf("%q has no value", e.text)
	}
	return v, err
}

// names lists the dimensions the expression uses.
func (e expression) names() map[string]bool {
	out := map[string]bool{}
	ast.Inspect(e.tree, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectorExpr); ok {
			n = s.X
		}
		if i, ok := n.(*ast.Ident); ok {
			out[i.Name] = true
			return false
		}
		return true
	})
	return out
}

// typed says whether a length was typed in instead of taken from a dimension. A
// number may only be 0, or a multiple of a half that a dimension is multiplied with
// or divided by.
func (e expression) typed() bool {
	number := func(n ast.Expr) (float64, bool) {
		lit, ok := n.(*ast.BasicLit)
		if !ok {
			return 0, false
		}
		v, err := strconv.ParseFloat(lit.Value, 64)
		return v, err == nil
	}
	var bad func(n ast.Expr, factor bool) bool
	bad = func(n ast.Expr, factor bool) bool {
		if v, ok := number(n); ok {
			return v != 0 && (!factor || v*2 != math.Trunc(v*2))
		}
		switch n := n.(type) {
		case *ast.ParenExpr:
			return bad(n.X, factor)
		case *ast.UnaryExpr:
			return bad(n.X, factor)
		case *ast.BinaryExpr:
			_, left := number(n.X)
			_, right := number(n.Y)
			factors := n.Op == token.MUL && !(left && right) || n.Op == token.QUO && !left
			return bad(n.X, factors) || bad(n.Y, factors)
		}
		return false
	}
	return bad(e.tree, false)
}

// work evaluates expressions until one fails; then the first mistake stays.
type work struct {
	dims map[string]Dim
	err  error
}

func (w *work) out(text string) float64 {
	e, err := read(text)
	if err == nil {
		var v float64
		if v, err = e.value(w.dims); err == nil {
			return snap(v)
		}
	}
	if w.err == nil {
		w.err = err
	}
	return 0
}

func (w *work) point(p [2]string) geom.Point { return geom.Point{w.out(p[0]), w.out(p[1])} }

func (w *work) limits(name string) (low, high float64) {
	d, ok := w.dims[name]
	if !ok && w.err == nil {
		w.err = fmt.Errorf("ipc uses the dimension %s, which is not in dims", name)
	}
	return d.low(), d.high()
}

// snap rounds to a tenth of a micrometre.
func snap(v float64) float64 { return math.Round(v*1e4) / 1e4 }

// expressions lists all of them, to look for typed lengths.
func (p *Package) expressions() []string {
	out := []string{p.Body[0], p.Body[1]}
	if p.BodyAt != nil {
		out = append(out, p.BodyAt[:]...)
	}
	for _, x := range p.Extra {
		out = append(out, x.Size[:]...)
		for _, at := range x.At {
			out = append(out, at[:]...)
		}
		if x.Drill != nil {
			out = append(out, x.Drill[:]...)
		}
	}
	for _, k := range p.Keepout {
		out = append(out, k[:]...)
	}
	if p.Rows != nil {
		out = append(out, p.Rows.Pitch)
		if p.Rows.Shift != nil {
			out = append(out, p.Rows.Shift[:]...)
		}
	}
	if l := p.Land; l != nil {
		for _, e := range []string{l.CX, l.CY, l.Length, l.Width} {
			if e != "" {
				out = append(out, e)
			}
		}
	}
	return out
}
