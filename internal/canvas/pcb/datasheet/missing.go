package datasheet

import (
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

// Gap is a fact a record lacks, and the rows of the datasheet it most likely stands
// in.
type Gap struct {
	Fact    string `json:"fact"`
	Meaning string `json:"meaning"`
	Rows    []Hit  `json:"rows,omitempty"`
}

// printed are the words datasheets use for the facts a record can lack.
var printed = map[string]string{
	"v_min":         "supply input voltage recommended operating min",
	"v_max":         "supply input voltage recommended operating max",
	"v_abs_max":     "absolute maximum supply input voltage",
	"i_supply_max":  "supply current consumption peak active max",
	"i_out_max":     "output current max",
	"v_out_nom":     "output voltage nominal",
	"v_dropout_max": "dropout voltage max",
	"vih_min":       "high-level input voltage VIH",
	"vil_max":       "low-level input voltage VIL",
	"theta_ja":      "junction-to-ambient thermal resistance",
	"t_j_max":       "junction temperature max",
	"v_f_max":       "forward voltage max",
	"i_f_max":       "forward current continuous DC max",
}

const likely = 6 // rows for a gap

// Missing lists the gaps of a record.
func Missing(r *parts.Record, doc *Document) []Gap {
	var out []Gap
	for _, key := range r.Missing() {
		scope, name, _ := parts.SplitFact(key)
		words := printed[name]
		if scope != "part" {
			words = scope + " V" + scope + " " + words
		}
		gap := Gap{Fact: key, Meaning: parts.Quantities[name].Meaning}
		for _, hit := range doc.search(words) {
			measured := slices.ContainsFunc(units.In(hit.Text), func(u units.Unit) bool { return parts.Fits(name, u) })
			if measured && len(units.Numbers(hit.Text)) > 0 && len(gap.Rows) < likely {
				gap.Rows = append(gap.Rows, hit)
			}
		}
		out = append(out, gap)
	}
	return out
}
