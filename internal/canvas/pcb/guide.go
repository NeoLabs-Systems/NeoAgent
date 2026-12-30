package pcb

import (
	_ "embed" // for the guide
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
)

//go:embed guide.md
var guideText string

// example is the record of the library the guide explains.
const example = "tmp102"

// guide is what the agent reads. What the program knows better, such as the parts
// there are, is filled in, so that the two never disagree.
var guide = strings.NewReplacer(
	"{{library}}", library(),
	"{{record}}", record(),
	"{{kinds}}", strings.Join(parts.Kinds, ", "),
	"{{pintypes}}", words(parts.PinTypes),
	"{{requirements}}", strings.Join(parts.Requirements, ", "),
	"{{quantities}}", quantities(),
).Replace(guideText)

func words(types []parts.PinType) string {
	var out []string
	for _, t := range types {
		out = append(out, string(t))
	}
	return strings.Join(out, ", ")
}

func library() string {
	var b strings.Builder
	for _, id := range slices.Sorted(maps.Keys(parts.Library())) {
		r, names := parts.Library()[id], []string{}
		for _, p := range r.Pins {
			if !slices.Contains(names, p.Name) {
				names = append(names, p.Name)
			}
		}
		fmt.Fprintf(&b, "- `%s` — %s, %s. Pins: %s.\n", id, r.Description, r.MPN, strings.Join(names, ", "))
	}
	return strings.TrimSuffix(b.String(), "\n")
}

var provenWith = regexp.MustCompile(`"datasheet": .*\n\s*"datasheet_sha256": .*\n`)

// record is a complete record as an author would write it, with a file in place of
// the address.
func record() string {
	return provenWith.ReplaceAllString(strings.TrimSpace(parts.Text(example)), `"datasheet": "datasheets/`+example+".pdf\",\n")
}

func quantities() string {
	out := make([]string, 0, len(parts.Quantities))
	for _, name := range slices.Sorted(maps.Keys(parts.Quantities)) {
		out = append(out, fmt.Sprintf("`%s` (%s)", name, parts.Quantities[name].Meaning))
	}
	return strings.Join(out, ", ")
}
