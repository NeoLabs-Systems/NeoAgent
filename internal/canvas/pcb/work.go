package pcb

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/circuit"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/drc"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/fab"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/layout"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/look"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/readback"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/situations"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/source"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// work is a board with everything that was made from it. While its records are
// unfinished there is only what was found out about those.
type work struct {
	records []partFacts
	waits   *canvas.SourceError // why there is no board yet

	board   *source.Board
	study   *circuit.Study
	layout  *board.Layout
	print   *ink.Ink
	files   map[string][]byte
	curves  []situations.Curve
	reports []*verdict.Report
}

func (w *work) add(reports ...*verdict.Report) { w.reports = append(w.reports, reports...) }

// make lays the board out and runs all checks. None waits for another to pass: the
// author sees everything that is wrong at once.
func (m *Module) make(ctx context.Context, w *work) error {
	d := w.board.Design
	w.study = circuit.Analyse(d)
	tried, curves := situations.Run(d, w.study)
	w.curves = curves
	var err error
	if w.layout, err = m.layouts.of(ctx, d, w.study); err != nil {
		return err
	}
	w.print = ink.Draw(d, w.layout)
	w.files = fab.Files(d, w.layout, w.print)
	w.add(w.study.Check(), tried, drc.Check(d, w.layout, w.study, w.print), readback.Check(d, w.layout, w.files))
	d.Waive(w.reports)
	return nil
}

// sketch shows the components of a board that is still being described.
func (m *Module) sketch(ctx context.Context, src canvas.Source) (*canvas.Result, error) {
	b, err := m.source.Read(ctx, src)
	if err != nil {
		return nil, err
	}
	l := layout.Sketch(b.Design)
	scene, assets, err := look.Scene(look.Board{Design: b.Design, Layout: l, Ink: ink.Draw(b.Design, l), Reports: []*verdict.Report{}}, []situations.Curve{})
	return &canvas.Result{Controls: b.Controls, Scene: scene, Assets: assets}, err
}

// layouts remembers the last ones. They are what takes time, and most changes to a
// source, such as a quote or a reason, leave them as they are.
type layouts struct {
	mu     sync.Mutex
	recent []laid // the last one used at the end
}

type laid struct {
	key    [sha256.Size]byte
	layout *board.Layout
}

const keptLayouts = 24

func (l *layouts) of(ctx context.Context, d *board.Design, s *circuit.Study) (*board.Layout, error) {
	key, err := layoutKey(d)
	if err != nil {
		return nil, err
	}
	if known := l.take(key); known != nil {
		return known, nil
	}
	made, err := layout.Make(ctx, d, s)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.recent = append(l.recent, laid{key, made})
	l.recent = l.recent[max(0, len(l.recent)-keptLayouts):]
	return made, nil
}

func (l *layouts) take(key [sha256.Size]byte) *board.Layout {
	l.mu.Lock()
	defer l.mu.Unlock()
	i := slices.IndexFunc(l.recent, func(k laid) bool { return k.key == key })
	if i < 0 {
		return nil
	}
	known := l.recent[i]
	l.recent = append(slices.Delete(l.recent, i, i+1), known)
	return known.layout
}

// layoutKey is a digest of a design without what no layout depends on.
func layoutKey(d *board.Design) ([sha256.Size]byte, error) {
	same := *d
	same.Name, same.Version, same.Color, same.Waivers, same.Unused = "", "", "", nil, nil
	same.Comps = slices.Clone(d.Comps)
	for i := range same.Comps {
		same.Comps[i].Line = 0
	}
	raw, err := json.Marshal(same)
	return sha256.Sum256(raw), err
}

// result is what the canvas gets to see.
func (w *work) result() (*canvas.Result, error) {
	out := &canvas.Result{Facts: w.facts(), Findings: w.findings(), Kept: w}
	if w.board == nil {
		out.Scene = map[string]any{"board": nil, "waits": w.waits.Message, "reports": w.reports}
		return out, nil
	}
	out.Controls = w.board.Controls
	out.Findings = append(slices.Clone(w.board.Findings), out.Findings...)
	var err error
	out.Scene, out.Assets, err = look.Scene(w.shown(), w.curves)
	return out, err
}

func (w *work) shown() look.Board {
	return look.Board{Design: w.board.Design, Layout: w.layout, Ink: w.print, Reports: w.reports}
}

const named = 10 // open findings in a refusal

// open names the findings that keep the board from being made.
func (w *work) open() []string {
	var out []string
	for _, r := range w.reports {
		for _, f := range r.Findings {
			if f.Waived == "" && (f.Level == verdict.Fault || f.Level == verdict.Gap) {
				out = append(out, f.Rule+" "+f.At)
			}
		}
	}
	if more := len(out) - named; more > 0 {
		out = append(out[:named], fmt.Sprintf("and %d more", more))
	}
	return out
}

// facts are what the agent learns about a board.
type facts struct {
	Checks   []checked    `json:"checks"`
	Board    *boardFacts  `json:"board,omitempty"`
	Supplies []supplyFact `json:"supplies,omitempty"`
	Records  []partFacts  `json:"records,omitempty"`
}

// checked is how a stage of checks went.
type checked struct {
	Stage   string `json:"stage"`
	Verdict string `json:"verdict"`
	Judged  int    `json:"judged"`
	Faults  int    `json:"faults,omitempty"`
	Gaps    int    `json:"gaps,omitempty"`
	Waived  int    `json:"waived,omitempty"`
}

type boardFacts struct {
	Width      float64 `json:"width"`
	Height     float64 `json:"height"`
	Components int     `json:"components"`
	Covered    int     `json:"covered_percent"`
	Track      int     `json:"track_mm"`
	Vias       int     `json:"vias"`
}

type supplyFact struct {
	Net  string  `json:"net"`
	Min  float64 `json:"min_v"`
	Max  float64 `json:"max_v"`
	Amps float64 `json:"max_a"`
}

func round(v float64) float64 { return math.Round(v*1000) / 1000 }

func (w *work) facts() facts {
	out := facts{Records: w.records}
	for _, r := range w.reports {
		c := checked{Stage: r.Stage, Verdict: r.Verdict(), Judged: r.Judged, Faults: r.Count(verdict.Fault), Gaps: r.Count(verdict.Gap)}
		for _, f := range r.Findings {
			if f.Waived != "" {
				c.Waived++
			}
		}
		out.Checks = append(out.Checks, c)
	}
	if w.layout == nil {
		return out
	}
	track := 0.0
	for _, t := range w.layout.Tracks {
		track += t.A.To(t.B)
	}
	out.Board = &boardFacts{
		Width: round(w.layout.Outline.W), Height: round(w.layout.Outline.H), Components: len(w.board.Comps),
		Covered: int(100 * drc.Covered(w.board.Design, w.layout)), Track: int(track), Vias: len(w.layout.Vias),
	}
	for net, v := range w.study.Volts {
		if v.Known && v.Max > 0 {
			out.Supplies = append(out.Supplies, supplyFact{w.board.Nets[net].Name, round(v.Min), round(v.Max), round(w.study.Amps[net])})
		}
	}
	return out
}

// told is how many findings the agent reads at once. More would hide what matters.
const told = 40

var severity = []verdict.Level{verdict.Fault, verdict.Gap, verdict.Look, verdict.Warning}

// findings are what the agent has to deal with, the worst first.
func (w *work) findings() []canvas.Finding {
	var out []canvas.Finding
	if w.waits != nil {
		out = append(out, canvas.Finding{Kind: string(verdict.Fault), Text: "there is no board yet: " + w.waits.Error()})
	}
	var all []verdict.Finding
	for _, r := range w.reports {
		for _, f := range r.Findings {
			if f.Waived == "" && f.Level != verdict.Note {
				all = append(all, f)
			}
		}
	}
	slices.SortStableFunc(all, func(a, b verdict.Finding) int {
		return cmp.Compare(slices.Index(severity, a.Level), slices.Index(severity, b.Level))
	})
	for _, f := range all[:min(len(all), told)] {
		out = append(out, canvas.Finding{Kind: string(f.Level), Text: f.Text, Where: f.Rule + " " + f.At})
	}
	if more := len(all) - told; more > 0 {
		out = append(out, canvas.Finding{Kind: string(verdict.Note), Text: "there are more findings like these", Count: more})
	}
	return out
}
