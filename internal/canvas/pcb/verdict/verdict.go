// Package verdict is how the checks of a board say what they found.
package verdict

import (
	"encoding/json"
	"fmt"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// Level is how bad a finding is.
type Level string

// The levels. A fault and a gap keep a board from being made, the others do not.
const (
	Fault   Level = "fault"   // proven wrong
	Gap     Level = "gap"     // cannot be judged, something is missing
	Look    Level = "look"    // a person has to compare it
	Warning Level = "warning" // allowed, but risky
	Note    Level = "note"    // good to know
)

// Finding is one thing a check found.
type Finding struct {
	Level Level  `json:"level"`
	Rule  string `json:"rule"`
	// At is the pin, net or part it is about.
	At   string `json:"at,omitempty"`
	Text string `json:"text"`
	// Spot is where on the board it is.
	Spot *geom.Point `json:"spot,omitempty"`
	// Waived is the reason why this one is meant to be so.
	Waived string `json:"waived,omitempty"`
}

// Report is what a stage of checks says. Judged counts what it really looked at, so
// that a stage that looked at nothing never reads as passed.
type Report struct {
	Stage    string    `json:"stage"`
	Judged   int       `json:"judged"`
	Findings []Finding `json:"findings"`
}

// Add notes a finding.
func (r *Report) Add(level Level, rule, at, format string, args ...any) *Finding {
	r.Findings = append(r.Findings, Finding{Level: level, Rule: rule, At: at, Text: fmt.Sprintf(format, args...)})
	return &r.Findings[len(r.Findings)-1]
}

// Fault notes something that is proven wrong.
func (r *Report) Fault(rule, at, format string, args ...any) *Finding {
	return r.Add(Fault, rule, at, format, args...)
}

// On says where on the board a finding is.
func (f *Finding) On(spot geom.Point) { f.Spot = &spot }

// Count is the number of findings of a level that are not waived.
func (r *Report) Count(level Level) int {
	n := 0
	for _, f := range r.Findings {
		if f.Level == level && f.Waived == "" {
			n++
		}
	}
	return n
}

// Open is the number of findings that keep the board from being made.
func (r *Report) Open() int { return r.Count(Fault) + r.Count(Gap) }

// Verdict is the result in one word.
func (r *Report) Verdict() string {
	switch {
	case r.Count(Fault) > 0:
		return "failed"
	case r.Count(Gap) > 0:
		return "incomplete"
	case r.Judged == 0:
		return "not run"
	}
	return "passed"
}

// MarshalJSON adds the verdict, so that nobody who reads a report has to work it out.
func (r *Report) MarshalJSON() ([]byte, error) {
	type plain Report
	return json.Marshal(struct {
		*plain
		Verdict string `json:"verdict"`
	}{(*plain)(r), r.Verdict()})
}
