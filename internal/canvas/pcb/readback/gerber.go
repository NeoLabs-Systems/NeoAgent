package readback

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// object is one thing a Gerber file draws: a line, a flash or an area.
type object struct {
	dark  bool // draws, otherwise it clears what is there
	kind  objectKind
	tool  aperture     // of lines and flashes
	reach []geom.Point // the ends of a line, the place of a flash, the border of an area
}

type objectKind int

const (
	line objectKind = iota
	flash
	area
)

// aperture is the shape a plotter draws with: C is round, R a rectangle, O has round
// ends.
type aperture struct {
	form byte
	w, h float64
}

// plot is a Gerber file that has been read.
type plot struct {
	function string // what the file says it is for
	objects  []object
}

// gerberReader is the state of a plotter while a file is read.
type gerberReader struct {
	plot
	tools   map[string]aperture
	tool    string
	at      geom.Point
	dark    bool
	inArea  bool
	border  []geom.Point
	scale   float64
	metric  bool
	stopped bool
}

// readGerber understands what board makers have to: a file it cannot read to the end
// is not one to send.
func readGerber(text string) (*plot, error) {
	r := &gerberReader{tools: map[string]aperture{}, dark: true}
	for _, word := range strings.Split(text, "*") {
		word = strings.Trim(word, "% \t\r\n")
		if word == "" {
			continue
		}
		if r.stopped {
			return nil, fmt.Errorf("there is more behind the end of the file: %q", word)
		}
		if err := r.word(word); err != nil {
			return nil, err
		}
	}
	switch {
	case !r.stopped:
		return nil, errors.New("the file has no end, a part of it is missing")
	case !r.metric:
		return nil, errors.New("the file is not in millimetres")
	}
	return &r.plot, nil
}

func (r *gerberReader) word(word string) error {
	switch word {
	case "MOMM":
		r.metric = true
	case "LPD", "LPC":
		r.dark = word == "LPD"
	case "G36":
		r.inArea = true
	case "G37":
		r.closeArea()
		r.inArea = false
	case "M02":
		r.stopped = true
	case "G01", "G75": // straight lines, and how arcs would be written
	default:
		return r.longer(word)
	}
	return nil
}

func (r *gerberReader) longer(word string) error {
	switch {
	case strings.HasPrefix(word, "TF.FileFunction,"):
		r.function = strings.TrimPrefix(word, "TF.FileFunction,")
	case strings.HasPrefix(word, "G04"), strings.HasPrefix(word, "TF"), strings.HasPrefix(word, "TO"), strings.HasPrefix(word, "TD"), strings.HasPrefix(word, "TA"):
		// Comments and names draw nothing.
	case strings.HasPrefix(word, "FSLAX"):
		var whole, digits int
		if _, err := fmt.Sscanf(word, "FSLAX%1d%1d", &whole, &digits); err != nil {
			return fmt.Errorf("the number format %q is unknown", word)
		}
		r.scale = math.Pow10(-digits)
	case strings.HasPrefix(word, "ADD"):
		return r.define(word[3:])
	case word[0] == 'D':
		r.tool = word[1:]
	case word[0] == 'X' || word[0] == 'Y':
		return r.move(word)
	default:
		return fmt.Errorf("the command %q is unknown", word)
	}
	return nil
}

// define reads an aperture such as "10R,1.5X0.8".
func (r *gerberReader) define(word string) error {
	number := strings.TrimLeft(word, "0123456789")
	name := word[:len(word)-len(number)]
	form, sizes, ok := strings.Cut(number, ",")
	w, h, two := strings.Cut(sizes, "X")
	if !two {
		h = w
	}
	width, err := strconv.ParseFloat(w, 64)
	height, wrong := strconv.ParseFloat(h, 64)
	if err != nil || wrong != nil || !ok || len(form) != 1 || !strings.Contains("CRO", form) {
		return fmt.Errorf("the aperture %q is unknown", word)
	}
	r.tools[name] = aperture{form[0], width, height}
	return nil
}

// move goes to a point and draws, moves or flashes. A coordinate that is left out
// stays as it was.
func (r *gerberReader) move(word string) error {
	coordinates, operation, _ := strings.Cut(word, "D")
	to := r.at
	x, y, both := strings.Cut(coordinates, "Y")
	for axis, digits := range []string{strings.TrimPrefix(x, "X"), y} {
		if digits == "" && (axis == 0 || !both) {
			continue
		}
		n, err := strconv.ParseInt(digits, 10, 64)
		if err != nil || r.scale == 0 {
			return fmt.Errorf("the position %q cannot be read", word)
		}
		to[axis] = float64(n) * r.scale
	}
	from := r.at
	r.at = to
	switch {
	case r.inArea && operation == "02":
		r.closeArea()
		r.border = []geom.Point{to}
		return nil
	case r.inArea && operation == "01":
		r.border = append(r.border, to)
		return nil
	case operation == "02":
		return nil
	}
	tool, ok := r.tools[r.tool]
	switch {
	case !ok:
		return fmt.Errorf("%q uses the aperture D%s, which is not defined", word, r.tool)
	case operation == "01" && tool.form == 'C':
		r.objects = append(r.objects, object{r.dark, line, tool, []geom.Point{from, to}})
	case operation == "03":
		r.objects = append(r.objects, object{r.dark, flash, tool, []geom.Point{to}})
	default:
		return fmt.Errorf("the operation in %q is unknown", word)
	}
	return nil
}

func (r *gerberReader) closeArea() {
	if len(r.border) > 2 {
		r.objects = append(r.objects, object{dark: r.dark, kind: area, reach: r.border})
	}
	r.border = nil
}
