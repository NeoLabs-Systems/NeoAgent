package situations

import "math"

// network is a circuit made of simple elements. Node 0 is ground.
type network struct {
	nodes      int
	resistors  []resistor
	capacitors []capacitor
	inductors  []inductor
	sources    []source
	loads      []load
	regulators []regulator
}

type resistor struct {
	a, b int
	ohms float64
}

// capacitor has a small resistor inside.
type capacitor struct {
	a, b         int
	farads, ohms float64
}

type inductor struct {
	a, b    int
	henries float64
}

// source holds a node at a voltage, which it reaches after some time.
type source struct {
	node        int
	volts, rise float64
}

// load takes a constant current above the knee and acts as a resistor below it.
type load struct {
	node       int
	amps, knee float64
}

// regulator is a linear regulator. It works while its enable node is high enough,
// and brings the output up over some time.
type regulator struct {
	in, out, enable int
	enabled         float64 // the voltage at the enable node that switches it on
	volts           float64
	ohms            float64 // of its transistor when that is fully on
	limit           float64 // of its current
	soft            float64 // seconds it takes to start
	held            bool    // the current stays what it was: it has not reacted yet
}

// node adds one to the network.
func (n *network) node() int {
	n.nodes++
	return n.nodes - 1
}

// What a regulator can be doing.
const (
	off        = iota
	regulating // the output is what it should be
	open       // fully on, but the input is too low
	limiting   // at its highest current
	idle       // the output is higher than it should be
)

// outputOhms is the output resistance of a regulator that regulates.
const outputOhms = 0.02

// state is a network at a moment.
type state struct {
	time      float64
	volts     []float64 // by node
	charge    []float64 // the voltage inside each capacitor
	capacitor []float64 // the current through each
	inductor  []float64 // the same
	on        []bool    // by regulator
	target    []float64 // what a regulator that starts is at
	amps      []float64 // what each regulator delivers
}

func (n *network) dark() *state {
	return &state{
		volts: make([]float64, n.nodes), charge: make([]float64, len(n.capacitors)), capacitor: make([]float64, len(n.capacitors)), inductor: make([]float64, len(n.inductors)),
		on: make([]bool, len(n.regulators)), target: make([]float64, len(n.regulators)), amps: make([]float64, len(n.regulators)),
	}
}

// wave is what the voltages did.
type wave struct {
	time  []float64
	volts [][]float64 // by step, then by node
}

func (w *wave) last() []float64 { return w.volts[len(w.volts)-1] }

// then adds what came after.
func (w *wave) then(more *wave) {
	w.time = append(w.time, more.time[1:]...)
	w.volts = append(w.volts, more.volts[1:]...)
}

// lowest and highest are how far a node went.
func (w *wave) lowest(node int) float64 {
	low := math.Inf(1)
	for _, v := range w.volts {
		low = min(low, v[node])
	}
	return low
}

func (w *wave) highest(node int) float64 {
	high := math.Inf(-1)
	for _, v := range w.volts {
		high = max(high, v[node])
	}
	return high
}

// solver goes through time, with the trapezoidal rule (2) or backward Euler (1).
// What the equations look like depends only on the rule and on what the regulators
// and loads are doing, so each form of them is worked out once.
type solver struct {
	*network
	step    float64
	size    int
	factors map[string]*factors
	form    []byte    // what everything is doing right now
	right   []float64 // the right side of the equations, then their answer
}

// run goes on from a state for some steps and leaves the state at their end.
func (n *network) run(s *state, step float64, steps int) *wave {
	size := n.nodes - 1 + len(n.inductors) + len(n.sources)
	v := &solver{
		network: n, step: step, size: size, factors: map[string]*factors{},
		form: make([]byte, 1+len(n.regulators)+len(n.loads)), right: make([]float64, size),
	}
	w := &wave{time: []float64{s.time}, volts: [][]float64{append([]float64(nil), s.volts...)}}
	for i := range steps {
		// Without coils nothing can swing, and the blunt rule never does. With them it
		// takes only the first steps, so that the jump at the start does no harm.
		rule := 2.0
		if i < 2 || len(n.inductors) == 0 {
			rule = 1
		}
		s.time += step
		v.advance(s, rule)
		w.time = append(w.time, s.time)
		w.volts = append(w.volts, append([]float64(nil), s.volts...))
	}
	return w
}

// advance takes one step. What the regulators do follows from the answer, so it is
// guessed first and corrected until it fits.
func (v *solver) advance(s *state, rule float64) {
	doing := v.form[1 : 1+len(v.regulators)]
	v.form[0] = byte(rule)
	for i, l := range v.loads {
		v.form[1+len(v.regulators)+i] = 0
		if s.volts[l.node] < l.knee && l.amps > 0 {
			v.form[1+len(v.regulators)+i] = 1
		}
	}
	for i, r := range v.regulators {
		switch {
		case r.held:
			doing[i] = limiting
		case s.on[i]:
			doing[i] = regulating
		default:
			doing[i] = off
		}
	}
	const tries = 6
	for try := range tries {
		v.fill(s, rule)
		v.solve()
		if !v.correct(s, doing) || try == tries-1 {
			break
		}
	}
	v.keep(s, rule)
}

// at is the voltage of a node in the answer.
func (v *solver) at(node int) float64 {
	if node == 0 {
		return 0
	}
	return v.right[node-1]
}

// aim is the voltage a regulator is at while it starts.
func (r *regulator) aim(target float64) float64 { return min(target, r.volts) }

// flows is the current a regulator delivers in the answer.
func (v *solver) flows(s *state, i int, doing byte) float64 {
	r := &v.regulators[i]
	switch {
	case r.held:
		return s.amps[i]
	case doing == regulating:
		return (r.aim(s.target[i]) - v.at(r.out)) / outputOhms
	case doing == open:
		return (v.at(r.in) - v.at(r.out)) / r.ohms
	case doing == limiting:
		return r.limit
	}
	return 0
}

// correct changes what does not fit the answer and says whether anything did.
func (v *solver) correct(s *state, doing []byte) bool {
	changed := false
	for i := range v.regulators {
		r := &v.regulators[i]
		if r.held || doing[i] == off {
			continue
		}
		in, out, amps, aim := v.at(r.in), v.at(r.out), v.flows(s, i, doing[i]), r.aim(s.target[i])
		next := doing[i]
		switch {
		case next == regulating && amps < -1e-9:
			next = idle
		case next == regulating && in-out < amps*r.ohms-1e-9:
			next = open
		case (next == regulating || next == open) && amps > r.limit+1e-9:
			next = limiting
		case next == limiting && in-out < r.limit*r.ohms-1e-9:
			next = open
		case next == open && out > r.volts+1e-6, next == limiting && out > aim+1e-6, next == idle && out < aim-1e-9:
			next = regulating
		}
		changed = changed || next != doing[i]
		doing[i] = next
	}
	return changed
}

// In one step a capacitor is a resistor of step/(rule·C) with a current source
// beside it, which remembers what is stored. With the resistor inside, share of both
// is seen from outside.
func (v *solver) stored(s *state, i int, rule float64) float64 {
	amps := rule * v.capacitors[i].farads / v.step * s.charge[i]
	if rule > 1 {
		amps += s.capacitor[i]
	}
	return amps
}

func (v *solver) share(c capacitor, rule float64) float64 {
	return 1 / (1 + rule*c.farads/v.step*c.ohms)
}

// fill writes the right side of the equations.
func (v *solver) fill(s *state, rule float64) {
	clear(v.right)
	into := func(node int, amps float64) {
		if node > 0 {
			v.right[node-1] += amps
		}
	}
	for i, c := range v.capacitors {
		amps := v.stored(s, i, rule) * v.share(c, rule)
		into(c.a, amps)
		into(c.b, -amps)
	}
	for i, l := range v.inductors {
		row := v.nodes - 1 + i
		v.right[row] = -rule * l.henries / v.step * s.inductor[i]
		if rule > 1 {
			v.right[row] -= s.volts[l.a] - s.volts[l.b]
		}
	}
	for i, u := range v.sources {
		share := 1.0
		if u.rise > 0 {
			share = min(1, s.time/u.rise)
		}
		v.right[v.nodes-1+len(v.inductors)+i] = u.volts * share
	}
	for i, l := range v.loads {
		if v.form[1+len(v.regulators)+i] == 0 {
			into(l.node, -l.amps)
		}
	}
	for i := range v.regulators {
		r := &v.regulators[i]
		var amps float64
		switch doing := v.form[1+i]; {
		case r.held:
			amps = s.amps[i]
		case doing == regulating:
			amps = r.aim(s.target[i]) / outputOhms
		case doing == limiting:
			amps = r.limit
		}
		into(r.out, amps)
		into(r.in, -amps)
	}
}

// solve answers the equations in their present form.
func (v *solver) solve() {
	f, ok := v.factors[string(v.form)]
	if !ok {
		f = factorise(v.matrix())
		v.factors[string(v.form)] = f
	}
	f.solve(v.right)
}

// matrix is the left side of the equations: one row per node, then one per inductor
// and source for its current.
func (v *solver) matrix() [][]float64 {
	m := make([][]float64, v.size)
	for i := range m {
		m[i] = make([]float64, v.size)
	}
	add := func(row, column int, g float64) {
		if row > 0 && column > 0 {
			m[row-1][column-1] += g
		}
	}
	join := func(a, b int, g float64) {
		add(a, a, g)
		add(b, b, g)
		add(a, b, -g)
		add(b, a, -g)
	}
	for i := 1; i < v.nodes; i++ {
		add(i, i, 1e-9) // nothing hangs completely in the air
	}
	for _, r := range v.resistors {
		join(r.a, r.b, 1/max(r.ohms, 1e-6))
	}
	rule := float64(v.form[0])
	for _, c := range v.capacitors {
		join(c.a, c.b, rule*c.farads/v.step*v.share(c, rule))
	}
	for i, l := range v.inductors {
		row := v.nodes + i
		add(l.a, row, 1)
		add(row, l.a, 1)
		add(l.b, row, -1)
		add(row, l.b, -1)
		add(row, row, -rule*l.henries/v.step)
	}
	for i, u := range v.sources {
		row := v.nodes + len(v.inductors) + i
		add(u.node, row, 1)
		add(row, u.node, 1)
	}
	for i, l := range v.loads {
		if v.form[1+len(v.regulators)+i] == 1 {
			join(l.node, 0, l.amps/max(l.knee, 0.1))
		}
	}
	for i, r := range v.regulators {
		switch v.form[1+i] {
		case regulating:
			join(r.out, 0, 1/outputOhms)
			add(r.in, r.out, -1/outputOhms) // the input carries the same current
		case open:
			join(r.in, r.out, 1/r.ohms)
		}
	}
	return m
}

// keep takes the answer over into the state.
func (v *solver) keep(s *state, rule float64) {
	for i, c := range v.capacitors {
		volts := v.at(c.a) - v.at(c.b)
		s.capacitor[i] = (rule*c.farads/v.step*volts - v.stored(s, i, rule)) * v.share(c, rule)
		s.charge[i] = volts - s.capacitor[i]*c.ohms
	}
	for i := range v.inductors {
		s.inductor[i] = v.right[v.nodes-1+i]
	}
	for i := range v.regulators {
		r := &v.regulators[i]
		s.amps[i] = v.flows(s, i, v.form[1+i])
		if s.on[i] = v.at(r.enable) >= r.enabled; s.on[i] {
			s.target[i] = min(s.target[i]+r.volts*v.step/max(r.soft, v.step), r.volts)
		} else {
			s.target[i] = max(0, v.at(r.out))
		}
	}
	copy(s.volts[1:], v.right)
}
