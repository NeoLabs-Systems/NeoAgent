package look

import (
	"image"
	"math"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/parallel"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/situations"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// scene is a board for the viewer. Nets and components are named by their place in
// the lists, -1 for none. All lengths are millimetres on the board, y up.
type scene struct {
	Board      boardInfo          `json:"board"`
	Components []compInfo         `json:"components"`
	Nets       []netInfo          `json:"nets"`
	Tracks     []trackInfo        `json:"tracks"`
	Vias       []viaInfo          `json:"vias"`
	Fills      [2][]path          `json:"fills"` // rings; those that run clockwise are holes
	FillNet    int                `json:"fillNet"`
	Drills     []path             `json:"drills"` // of the components
	Ink        [2]inkInfo         `json:"ink"`
	Open       []openInfo         `json:"open"`
	Circuit    circuitInfo        `json:"circuit"`
	Reports    []*verdict.Report  `json:"reports"`
	Curves     []situations.Curve `json:"curves"`
	Solids     []solidInfo        `json:"solids"` // in solids.bin
	Grain      float64            `json:"grain"`  // the step of their points
}

type boardInfo struct {
	Name      string  `json:"name"`
	Version   string  `json:"version"`
	Color     string  `json:"color"`
	Width     float64 `json:"width"`
	Height    float64 `json:"height"`
	Corner    float64 `json:"corner"`
	Thickness float64 `json:"thickness"`
	Outline   path    `json:"outline"`
}

type compInfo struct {
	Ref     string    `json:"ref"`
	Kind    string    `json:"kind"`
	Value   string    `json:"value,omitempty"`
	Package string    `json:"package,omitempty"`
	About   string    `json:"about,omitempty"`
	Body    path      `json:"body"`
	Pads    []padInfo `json:"pads"`
}

type padInfo struct {
	Pin   string `json:"pin"`
	Name  string `json:"name,omitempty"`
	Net   int    `json:"net"`
	Both  bool   `json:"both,omitempty"` // on both layers
	Shape path   `json:"shape"`
}

type netInfo struct {
	Name string `json:"name"`
	Kind string `json:"kind"` // ground, supply or signal
}

type trackInfo struct {
	Net    int     `json:"net"`
	Layer  int     `json:"layer"`
	Width  float64 `json:"width"`
	Points path    `json:"points"`
}

type viaInfo struct {
	Net      int     `json:"net"`
	At       path    `json:"at"`
	Diameter float64 `json:"diameter"`
	Drill    float64 `json:"drill"`
}

type inkInfo struct {
	Lines []lineInfo `json:"lines"`
	Dots  []path     `json:"dots"`
}

type lineInfo struct {
	Width  float64 `json:"width"`
	Points path    `json:"points"`
}

// openInfo is a connection that has no track yet.
type openInfo struct {
	Net    int  `json:"net"`
	Points path `json:"points"`
}

// circuitInfo is the circuit in pieces, and where they go on a wide and on a tall
// screen.
type circuitInfo struct {
	Groups [][]mark  `json:"groups"`
	Wide   sheetInfo `json:"wide"`
	Tall   sheetInfo `json:"tall"`
}

type sheetInfo struct {
	Box path `json:"box"` // lower left and upper right
	At  path `json:"at"`  // by group: what to move it by
}

func (b Board) circuit() circuitInfo {
	out, groups := circuitInfo{Groups: [][]mark{}}, b.groups()
	for _, g := range groups {
		out.Groups = append(out.Groups, g.marks)
	}
	on := func(shape float64) sheetInfo {
		at, box := spread(groups, shape)
		for i, g := range groups {
			at[i] = at[i].Sub(geom.Point{g.box.Lo[0], g.box.Hi[1]})
		}
		return sheetInfo{path{box.Lo, box.Hi}, at}
	}
	out.Wide, out.Tall = on(wide), on(tall)
	return out
}

// Scene is everything the viewer needs: the board as numbers, and the files with its
// bodies and what its faces look like.
func Scene(b Board, curves []situations.Curve) (any, map[string]canvas.Asset, error) {
	d, l := b.Design, b.Layout
	o := l.Outline
	s := &scene{
		Board:   boardInfo{d.Name, d.Version, d.Color, o.W, o.H, o.Corner, board.Thickness, o.Ring(0)},
		Nets:    b.nets(),
		FillNet: l.FillNet,
		Open:    b.unconnected(),
		Circuit: b.circuit(),
		Reports: b.Reports,
		Curves:  curves,
		// Lists without anything in them are lists too.
		Components: []compInfo{}, Tracks: []trackInfo{}, Vias: []viaInfo{}, Drills: []path{}, Fills: [2][]path{{}, {}},
		Ink: [2]inkInfo{{[]lineInfo{}, []path{}}, {[]lineInfo{}, []path{}}},
	}
	for i := range d.Comps {
		s.Components = append(s.Components, b.comp(i))
	}
	for _, t := range l.Tracks {
		s.Tracks = append(s.Tracks, trackInfo{t.Net, int(t.Layer), t.Width, path{t.A, t.B}})
	}
	for _, v := range l.Vias {
		s.Vias = append(s.Vias, viaInfo{v.Net, path{v.At}, v.Diameter, v.Drill})
	}
	for _, f := range l.Fills {
		for _, ring := range f.Region {
			s.Fills[f.Layer] = append(s.Fills[f.Layer], ring)
		}
	}
	for _, h := range d.Drills(l.Places) {
		s.Drills = append(s.Drills, h.Shape.Outline(0))
	}
	for _, layer := range board.Layers {
		for _, stroke := range b.Ink.Strokes[layer] {
			s.Ink[layer].Lines = append(s.Ink[layer].Lines, lineInfo{stroke.Width, stroke.Points})
		}
		for _, dot := range b.Ink.Dots[layer] {
			s.Ink[layer].Dots = append(s.Ink[layer].Dots, dot.Outline(0))
		}
	}
	assets, err := faces(b)
	if err != nil {
		return nil, nil, err
	}
	var file []byte
	s.Solids, s.Grain, file = b.solids()
	assets["solids.bin"] = canvas.Asset{ContentType: "application/octet-stream", Content: file}
	return s, assets, nil
}

func (b Board) nets() []netInfo {
	out := make([]netInfo, len(b.Design.Nets))
	rails := b.rails()
	for i, n := range b.Design.Nets {
		out[i] = netInfo{n.Name, "signal"}
		switch {
		case i == b.Design.Ground():
			out[i].Kind = "ground"
		case rails[i]:
			out[i].Kind = "supply"
		}
	}
	return out
}

func (b Board) comp(i int) compInfo {
	c, place := &b.Design.Comps[i], b.Layout.Places[i]
	out := compInfo{Ref: c.Ref, Kind: c.Kind, Value: c.Amount(), Package: c.Package, Body: place.Box(c.Footprint.Body).Corners(), Pads: []padInfo{}}
	if c.Record != nil {
		out.Value, out.About = c.Record.MPN, c.Record.Description
	}
	for _, p := range c.Footprint.Pads {
		if p.Bare {
			continue
		}
		pad := padInfo{Pin: p.Number, Net: b.Design.NetOf(board.Pin{Comp: i, Number: p.Pins()[0]}), Both: p.Drilled(), Shape: place.Shape(p.Shape()).Outline(0)}
		if pin := c.Pin(p.Pins()[0]); pin != nil && pin.Name != pin.Number {
			pad.Name = pin.Name
		}
		out.Pads = append(out.Pads, pad)
	}
	return out
}

// unconnected are the shortest lines that would join what belongs together.
func (b Board) unconnected() []openInfo {
	copper := b.Layout.Copper(b.Design)
	links := board.Link(copper, b.Layout.Fills, b.Layout.FillNet)
	pads := make([][]int, len(b.Design.Nets))
	for i, c := range copper {
		if c.Comp != board.NoComp && c.Net != board.NoNet {
			pads[c.Net] = append(pads[c.Net], i)
		}
	}
	out := []openInfo{}
	middle := func(i int) geom.Point { return copper[i].Shape.Box().Middle() }
	for net, all := range pads {
		for {
			var line path
			var join [2]int
			least := math.Inf(1)
			for k, i := range all {
				for _, j := range all[:k] {
					if far := middle(i).To(middle(j)); far < least && links.Root(i) != links.Root(j) {
						least, line, join = far, path{middle(i), middle(j)}, [2]int{i, j}
					}
				}
			}
			if line == nil {
				break
			}
			links.Join(join[0], join[1])
			out = append(out, openInfo{net, line})
		}
	}
	return out
}

// solids are the bare board and the components in one file, what is where in it, and
// the step of its points.
func (b Board) solids() (out []solidInfo, grain float64, file []byte) {
	var bodies []render.Body
	add := func(comp int, face string, body render.Body) {
		bodies = append(bodies, body)
		out = append(out, solidInfo{Comp: comp, Color: body.Color, Metal: body.Finish.Metal, Rough: 1 - body.Finish.Gloss, Face: face})
	}
	faces, walls := plate(b)
	for layer, face := range faces {
		add(board.NoComp, faceNames[layer], face)
	}
	for _, wall := range walls {
		add(board.NoComp, "", wall)
	}
	for _, part := range Bodies(b) {
		for _, body := range part.Bodies {
			add(part.Comp, "", body)
		}
	}
	grain = grainOf(bodies)
	for i, body := range bodies {
		m := body.Mesh()
		file = pack(file, m, grain)
		out[i].Points, out[i].Triangles = len(m.Points), len(m.Triangles)/3
	}
	return out, grain, file
}

var faceNames = [2]string{board.Top: "top", board.Back: "back"}

// faces are the pictures of both sides: top.png, top-finish.png, top-relief.png, and
// the same for back.
func faces(b Board) (map[string]canvas.Asset, error) {
	out := map[string]canvas.Asset{}
	var mu sync.Mutex
	var failed error
	var wait parallel.Group
	for layer, name := range faceNames {
		wait.Go(func() {
			skin := newSkin(b, board.Layer(layer), skinScale)
			for end, img := range map[string]*image.NRGBA{"": skin.color, "-finish": skin.finish, "-relief": skin.relief} {
				wait.Go(func() {
					data, err := render.PNG(img)
					mu.Lock()
					defer mu.Unlock()
					if err != nil {
						failed = err
					}
					out[name+end+".png"] = canvas.Asset{ContentType: "image/png", Content: data}
				})
			}
		})
	}
	wait.Wait()
	return out, failed
}
