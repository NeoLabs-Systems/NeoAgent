package ink

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// drawn is the font: letters as wide as they need to be, on a grid 12 steps high.
// A stroke is a list of points, x and y in hex; ~ marks the corner a curve bends
// towards.
var drawn = map[rune]string{
	'A': "00 4c 80|14 74", 'B': "06 56 ~86 83 ~80 50 00 0c 4c ~7c 79 ~76 46", 'C': "8a ~7c 4c ~0c 08 04 ~00 40 ~70 82",
	'D': "00 0c 3c ~8c 87 85 ~80 30 00", 'E': "7c 0c 00 70|06 66", 'F': "7c 0c 00|06 66", 'G': "8a ~7c 4c ~0c 08 04 ~00 40 ~80 84 86 56",
	'H': "00 0c|80 8c|06 86", 'I': "00 0c", 'J': "6c 64 ~60 30 ~00 03", 'K': "00 0c|8c 04|38 80", 'L': "0c 00 70",
	'M': "00 0c 45 8c 80", 'N': "00 0c 80 8c", 'O': "08 ~0c 4c ~8c 88 84 ~80 40 ~00 04 08", 'P': "00 0c 5c ~8c 89 ~86 56 06",
	'Q': "08 ~0c 4c ~8c 88 84 ~80 40 ~00 04 08|53 80", 'R': "00 0c 5c ~8c 89 ~86 56 06|46 80",
	'S': "8a ~7c 4c ~0c 09 ~07 46 ~85 83 ~80 40 ~10 02", 'T': "0c 8c|4c 40", 'U': "0c 04 ~00 40 ~80 84 8c", 'V': "0c 40 8c",
	'W': "0c 20 4a 60 8c", 'X': "00 8c|0c 80", 'Y': "0c 46 8c|46 40", 'Z': "0c 8c 00 80",
	'0': "08 ~0c 4c ~8c 88 84 ~80 40 ~00 04 08|35 57", '1': "09 3c 30", '2': "0a ~1c 4c ~8c 89 ~87 65 00 80", '3': "0c 8c 47 ~87 83 ~80 40 ~10 02",
	'4': "60 6c 03 83", '5': "7c 1c 07 47 ~87 84 ~80 40 ~10 02", '6': "6c ~0a 04 ~00 40 ~80 84 ~88 48 ~08 04", '7': "0c 8c 30",
	'8': "46 ~16 19 ~1c 4c ~7c 79 ~76 46 ~86 83 ~80 40 ~00 03 ~06 46", '9': "20 ~82 88 ~8c 4c ~0c 08 ~04 44 ~84 88",
	'-': "06 56", '+': "06 86|42 4a", '.': "00 01", ',': "11 00", '/': "00 6c", '_': "00 80", ':': "02 03|08 09", '=': "04 84|08 88",
	'(': "3c ~09 06 ~03 30", ')': "0c ~39 36 ~33 00", '#': "20 3c|60 7c|04 84|08 88", '~': "05 ~08 46 ~83 87", '*': "03 69|63 09|46 4b|46 41",
	'&': "80 1a ~1c 4c ~6c 6a ~68 26 ~04 02 ~00 30 ~60 84",
}

const (
	gridHeight = 12
	letterGap  = 3.6
	spaceWidth = 1.4 // on top of the gaps around it
)

type glyph struct {
	strokes [][]geom.Point
	width   float64
}

var font = func() map[rune]glyph {
	out := make(map[rune]glyph, len(drawn))
	for letter, strokes := range drawn {
		var g glyph
		for _, stroke := range strings.Split(strokes, "|") {
			g.strokes = append(g.strokes, g.read(stroke))
		}
		out[letter] = g
	}
	return out
}()

// read takes one stroke apart, bends its curves and keeps the width.
func (g *glyph) read(stroke string) []geom.Point {
	digit := func(c byte) float64 { return float64(strings.IndexByte("0123456789abcdef", c)) }
	var out []geom.Point
	var corner *geom.Point
	for _, word := range strings.Fields(stroke) {
		word, bend := strings.CutPrefix(word, "~")
		p := geom.Point{digit(word[0]), digit(word[1])}
		if bend {
			corner = &p
			continue
		}
		g.width = max(g.width, p[0])
		if corner == nil {
			out = append(out, p)
			continue
		}
		const steps = 5
		from := out[len(out)-1]
		for i := range steps {
			t := float64(i+1) / steps
			out = append(out, from.Scale((1-t)*(1-t)).Add(corner.Scale(2*t*(1-t))).Add(p.Scale(t*t)))
		}
		corner = nil
	}
	return out
}

// letters are the glyphs of a text. Accents are left off, what the font lacks
// becomes a space.
func letters(text string) []glyph {
	var out []glyph
	for _, c := range norm.NFD.String(strings.ToUpper(text)) {
		if unicode.Is(unicode.Mn, c) {
			continue
		}
		g, ok := font[c]
		if !ok {
			g.width = spaceWidth
		}
		out = append(out, g)
	}
	return out
}

// Width is how long a text of some height is.
func Width(text string, height float64) float64 {
	sum := -letterGap
	for _, g := range letters(text) {
		sum += g.width + letterGap
	}
	return max(sum, 0) * height / gridHeight
}

// Text draws a text around a middle, with lines of some width.
func Text(text string, middle geom.Point, height, width float64) []Stroke {
	unit := height / gridHeight
	at := middle.Sub(geom.Point{Width(text, height) / 2, height / 2})
	var out []Stroke
	for _, g := range letters(text) {
		for _, stroke := range g.strokes {
			points := make([]geom.Point, len(stroke))
			for i, p := range stroke {
				points[i] = at.Add(p.Scale(unit))
			}
			out = append(out, Stroke{points, width})
		}
		at[0] += (g.width + letterGap) * unit
	}
	return out
}
