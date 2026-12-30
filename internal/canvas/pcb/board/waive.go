package board

import (
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// waivable are the first letters of the rules that can have an exception, by stage.
// What a datasheet says and what stands in the finished files have none.
var waivable = map[string]string{"circuit": "E-", "situations": "S-", "layout": "L-"}

// Waive marks the findings that the author accepts, and complains about waivers that
// fit nothing.
func (d *Design) Waive(reports []*verdict.Report) {
	used := make([]bool, len(d.Waivers))
	for _, r := range reports {
		letter, ok := waivable[r.Stage]
		if !ok {
			continue
		}
		for i := range r.Findings {
			f := &r.Findings[i]
			for j, w := range d.Waivers {
				if f.Level != verdict.Note && f.Rule == w.Rule && strings.HasPrefix(w.Rule, letter) && covers(w.At, f.At) {
					f.Waived, used[j] = w.Why, true
				}
			}
		}
	}
	for _, r := range reports {
		letter, ok := waivable[r.Stage]
		for j, w := range d.Waivers {
			switch {
			case used[j] || !ok:
			case strings.HasPrefix(w.Rule, letter):
				r.Add(verdict.Warning, "E-WAIVER", w.At, "the exception for %s fits no finding: remove it, or it may hide a later fault", w.Rule)
			case r.Stage == "circuit" && !strings.ContainsAny(w.Rule[:min(1, len(w.Rule))], "ESL"):
				r.Fault("E-WAIVER", w.At, "%s cannot be waived: datasheets and finished files have no exceptions", w.Rule)
			}
		}
	}
}

// covers says whether a waiver for a place is one for a finding: "U2" covers all its
// pins, and "U2.9" also "U2.9(Thermal pad)".
func covers(waived, at string) bool {
	rest, ok := strings.CutPrefix(at, waived)
	return ok && (rest == "" || rest[0] == '.' || rest[0] == '(')
}
