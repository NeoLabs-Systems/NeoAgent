// Package units reads quantities the way people and datasheets write them.
package units

import (
	"math"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Fold gives characters that look alike in print the same one, and white space none.
func Fold(c rune) (rune, bool) {
	if better, ok := symbols[c]; ok {
		c = better
	}
	switch {
	case c >= 0xe000 && c <= 0xf8ff, c == '|', unicode.IsSpace(c), unicode.IsControl(c):
		return 0, false
	}
	return c, true
}

var symbols = map[rune]rune{
	// Old symbol fonts hide Greek letters in a private range.
	0xf06d: 'u', 0xf071: 'θ', 0xf051: 'θ', 0xf057: 'Ω', 0xf0b0: '°', 0xf0b1: '±', 0xf0a3: '≤', 0xf0b3: '≥', 0xf044: 'Δ', 0xf0b4: 'x', 0xf02d: '-', 0xf03d: '=',
	'µ': 'u', 'μ': 'u', 'Ω': 'Ω', 'ω': 'Ω', '−': '-', '–': '-', '—': '-', '‐': '-', '‑': '-', 0xad: '-',
	'‘': '\'', '’': '\'', '′': '\'', '“': '"', '”': '"', '×': 'x', '⨯': 'x', 'º': '°', '˚': '°',
}

func folded(s string, space bool) string {
	var out strings.Builder
	for _, c := range norm.NFKC.String(s) {
		if f, ok := Fold(c); ok {
			out.WriteRune(f)
		} else if space {
			out.WriteByte(' ')
		}
	}
	return out.String()
}

// Plain is the form in which two writings of the same text are equal: look-alikes
// folded, lower case, no white space.
func Plain(s string) string { return strings.ToLower(folded(s, false)) }

// Unit is a unit of measurement: what it measures and how many of the base unit it
// is. Ratio is a share of a supply voltage, written "xVDD".
type Unit struct {
	Of    Dimension
	Scale float64
}

// Dimension is what a unit measures.
type Dimension string

// The dimensions boards need.
const (
	None        Dimension = ""
	Volt        Dimension = "V"
	Ampere      Dimension = "A"
	Farad       Dimension = "F"
	Henry       Dimension = "H"
	Ohm         Dimension = "Ω"
	Watt        Dimension = "W"
	Hertz       Dimension = "Hz"
	Second      Dimension = "s"
	Metre       Dimension = "m"
	Celsius     Dimension = "°C"
	PerWatt     Dimension = "°C/W"
	Percent     Dimension = "%"
	PerMillion  Dimension = "ppm"
	SupplyRatio Dimension = "xV"
)

var whole = map[string]Unit{
	"": {None, 1}, "1": {None, 1}, "%": {Percent, 1}, "ppm": {PerMillion, 1},
	"mm": {Metre, 1e-3}, "millimeters": {Metre, 1e-3}, "millimetres": {Metre, 1e-3}, "MILLIMETERS": {Metre, 1e-3}, "um": {Metre, 1e-6},
	"in": {Metre, 25.4e-3}, "inch": {Metre, 25.4e-3}, "inches": {Metre, 25.4e-3}, "INCHES": {Metre, 25.4e-3}, "mil": {Metre, 25.4e-6}, "mils": {Metre, 25.4e-6},
	"°C/W": {PerWatt, 1}, "C/W": {PerWatt, 1}, "K/W": {PerWatt, 1}, "°C/Watt": {PerWatt, 1},
	"°C": {Celsius, 1}, "degC": {Celsius, 1}, "C": {Celsius, 1},
}

var bases = []struct {
	word string
	of   Dimension
}{
	{"Vpp", Volt}, {"VDC", Volt}, {"V", Volt}, {"A", Ampere}, {"F", Farad}, {"H", Henry}, {"Ohms", Ohm}, {"Ohm", Ohm}, {"ohm", Ohm}, {"Ω", Ohm},
	{"W", Watt}, {"Hz", Hertz}, {"s", Second},
}

var prefixes = map[string]float64{"": 1, "p": 1e-12, "n": 1e-9, "u": 1e-6, "m": 1e-3, "k": 1e3, "K": 1e3, "M": 1e6, "G": 1e9}

// ParseUnit reads a unit such as "mV", "kOhm", "uF", "°C/W" or "xVDD".
func ParseUnit(s string) (Unit, bool) {
	s = strings.TrimPrefix(strings.TrimRight(folded(s, false), ".,;)"), "(")
	if u, ok := whole[s]; ok {
		return u, true
	}
	if strings.HasPrefix(s, "xV") {
		return Unit{SupplyRatio, 1}, true
	}
	for _, b := range bases {
		if prefix, ok := strings.CutSuffix(s, b.word); ok {
			if scale, ok := prefixes[prefix]; ok {
				return Unit{b.of, scale}, true
			}
		}
	}
	return Unit{}, false
}

// Value reads a value of a dimension in base units: "100nF", "4k7", "5.1k", "2.2 uH".
func Value(s string, of Dimension) (float64, bool) {
	s = folded(s, false)
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		return v, true
	}
	if of == Ohm {
		if v, ok := resistance(s); ok {
			return v, true
		}
	}
	split := strings.IndexFunc(s, func(c rune) bool { return !strings.ContainsRune("0123456789.+-", c) })
	if split <= 0 {
		return 0, false
	}
	v, err := strconv.ParseFloat(s[:split], 64)
	u, ok := ParseUnit(s[split:])
	return v * u.Scale, err == nil && ok && u.Of == of
}

// resistance reads the short form in which the prefix can stand for the point.
func resistance(s string) (float64, bool) {
	at := strings.IndexAny(s, "RkKM")
	if at <= 0 || strings.Trim(s[at+1:], "0123456789") != "" {
		return 0, false
	}
	digits := s[:at]
	if after := s[at+1:]; after != "" {
		digits += "." + after
	}
	v, err := strconv.ParseFloat(digits, 64)
	if s[at] != 'R' {
		v *= prefixes[s[at:at+1]]
	}
	return v, err == nil
}

// Write gives a value with a prefix that makes it easy to read.
func Write(v float64, unit string) string {
	size, scale, prefix := math.Abs(v), 1.0, ""
	for _, step := range []struct {
		from   float64
		prefix string
	}{{1e6, "M"}, {1e3, "k"}, {1, ""}, {1e-3, "m"}, {1e-6, "u"}, {1e-9, "n"}, {1e-12, "p"}} {
		if size >= step.from*(1-1e-9) {
			scale, prefix = step.from, step.prefix
			break
		}
	}
	return Short(v/scale) + " " + prefix + unit
}

// Brief is Write for a value that was worked out: more than four digits would only
// look exact.
func Brief(v float64, of Dimension) string {
	if v != 0 {
		step := math.Pow(10, math.Floor(math.Log10(math.Abs(v)))-3)
		v = math.Round(v/step) * step
	}
	return Write(v, string(of))
}

// Short writes a number with up to three digits after the point.
func Short(v float64) string { return strconv.FormatFloat(math.Round(v*1000)/1000, 'f', -1, 64) }

// Close says whether two numbers are the same but for rounding.
func Close(a, b float64) bool {
	return math.Abs(a-b) <= 1e-6*max(math.Abs(a), math.Abs(b), 1e-15)
}

// Number is a number in a text. Unit has no dimension when none is written behind it.
type Number struct {
	Value float64
	Unit  Unit
}

// Numbers finds the numbers in a text. Digits that belong to a name, as in "R10" or
// "TLV755", are none.
func Numbers(s string) []Number {
	text := []rune(folded(s, true))
	at := func(i int) rune {
		if i < 0 || i >= len(text) {
			return ' '
		}
		return text[i]
	}
	digit := func(i int) bool { return at(i) >= '0' && at(i) <= '9' }
	var out []Number
	for i := 0; i < len(text); i++ {
		if !digit(i) && (at(i) != '.' || !digit(i+1) || digit(i-1) || unicode.IsLetter(at(i-1))) {
			continue
		}
		start, digits := i, ""
		for digit(i) || at(i) == '.' && digit(i+1) || at(i) == ',' && digit(i+1) && digit(i+2) && digit(i+3) && !digit(i+4) {
			if at(i) != ',' {
				digits += string(at(i))
			}
			i++
		}
		next := i
		i-- // the loop goes on behind the number
		v, err := strconv.ParseFloat(digits, 64)
		if before := at(start - 1); err != nil || unicode.IsLetter(before) && !strings.ContainsRune("ØøφΦ", before) {
			continue
		}
		if at(start-1) == '-' && !unicode.IsLetter(at(start-2)) && !digit(start-2) {
			v = -v
		}
		if at(next) == ' ' || at(next) == '-' && unicode.IsLetter(at(next+1)) {
			next++
		}
		end := min(next, len(text))
		for end < len(text) && !strings.ContainsRune(" ,;()0123456789", text[end]) {
			end++
		}
		n := Number{Value: v}
		if u, ok := ParseUnit(string(text[min(next, end):end])); ok && u.Of != None {
			n.Unit = u
		}
		out = append(out, n)
	}
	return out
}

// In lists the units in a text, whether or not they stand behind a number.
func In(s string) []Unit {
	var out []Unit
	for _, word := range strings.FieldsFunc(folded(s, true), func(c rune) bool { return strings.ContainsRune(" ,;()[]", c) }) {
		word = strings.TrimLeft(word, "0123456789.-+±")
		if u, ok := ParseUnit(word); ok && u.Of != None {
			out = append(out, u)
		}
	}
	return out
}
