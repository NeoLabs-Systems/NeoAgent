package datasheet

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var packageName = regexp.MustCompile(`\b((?:[A-Z]{0,3}SOT|SC|TO|SOD|[A-Z]{0,2}SOIC|SO|[A-Z]{0,3}SSOP|MSOP|[A-Z]{0,3}QFN|[A-Z]{0,3}DFN|[A-Z]{0,2}SON|PLCC|[A-Z]{0,2}QFP|DPAK|PDIP|DIP|[A-Z]*BGA|WLCSP))[- ]?(\d+)`)

// packagesIn lists the packages a text names, by family and first number:
// "SOT-23A-3" is "sot23".
func packagesIn(text string) []string {
	var out []string
	for _, m := range packageName.FindAllStringSubmatch(strings.ReplaceAll(text, "|", ""), -1) {
		out = append(out, strings.ReplaceAll(strings.ToLower(m[1]), "soic", "so")+m[2])
	}
	slices.Sort(out)
	return slices.Compact(out)
}

const outputName = `V\s?(?:R|OUT|O|NOM|REG)\b\s*(?:\(\s?(?:NOM|nom)\s?\))?`

var (
	belowOutput = regexp.MustCompile(`([0-9.]+)\s*V?\s*([<≤>≥])\s*` + outputName)
	aboveOutput = regexp.MustCompile(outputName + `\s*([=<≤>≥])\s*([0-9.]+)\s*V\b`)
)

// excludes finds a condition such as "3.3V ≤ VOUT < 5.0V" in a row that an output
// voltage does not meet. The row is then for another version of the part.
func excludes(row string, volts float64) (condition string, found bool) {
	row = strings.NewReplacer("|", "", "<=", "≤", ">=", "≥").Replace(row)
	holds := func(a float64, how string, b float64) bool {
		switch how {
		case "<":
			return a < b-1e-9
		case "≤":
			return a <= b+1e-9
		case ">":
			return a > b+1e-9
		case "≥":
			return a >= b-1e-9
		}
		return math.Abs(a-b) < 1e-6
	}
	for _, m := range belowOutput.FindAllStringSubmatch(row, -1) {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil && !holds(v, m[2], volts) {
			return strings.TrimSpace(m[0]), true
		}
	}
	for _, m := range aboveOutput.FindAllStringSubmatch(row, -1) {
		// "VOUT = 0V" describes a test, not a version.
		if v, err := strconv.ParseFloat(m[2], 64); err == nil && v > 0.3 && !holds(volts, m[1], v) {
			return strings.TrimSpace(m[0]), true
		}
	}
	return "", false
}

// otherPackage says why a row is for another package than those of the part, empty if
// it is not.
func otherPackage(row string, own []string) string {
	there := packagesIn(row)
	switch {
	case len(there) == 0 || slices.ContainsFunc(there, func(p string) bool { return slices.Contains(own, p) }):
		return ""
	case len(own) == 0:
		return "this row is for " + strings.Join(there, ", ") + ": name the package of this part in package.standard, so that the two can be compared"
	}
	return "this row is for " + strings.Join(there, ", ") + ", this part comes in " + strings.Join(own, ", ")
}
