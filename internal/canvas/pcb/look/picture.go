package look

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/parallel"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// view is what a picture shows, in the words of the guide. Without anything it is a
// sheet with the board from both sides and the copper of both layers.
//
// Show picks one large picture:
//
//	photo        the finished board from the front
//	back         the finished board turned over
//	copper       pads and tracks in front, each pad with the name of its net
//	copper-back  the same behind, seen through the board, so not mirrored
//	circuit      the circuit drawn from the nets
//	pads         the pads of a part with numbers and dimensions; needs a part
//
// Part, a name such as "U1", comes close to that component. Net, such as "SDA", picks
// out all that is connected to it, on the copper and in the circuit. Without a Show
// both give a sheet with everything about that part or net.
type view struct {
	Show string `json:"show"`
	Part string `json:"part"`
	Net  string `json:"net"`
}

var shows = []string{"photo", "back", "copper", "copper-back", "circuit", "pads"}

// The sizes of pictures.
const (
	largeWidth, largeHeight = 1600, 1200
	tileWidth, tileHeight   = 800, 600
)

// Picture draws a view as a PNG. An error says what of the view does not exist.
func Picture(ctx context.Context, b Board, raw json.RawMessage) ([]byte, error) {
	var v view
	if len(raw) > 0 {
		words := json.NewDecoder(bytes.NewReader(raw))
		words.DisallowUnknownFields()
		if err := words.Decode(&v); err != nil {
			return nil, fmt.Errorf("the view is not understood, it has show, part and net: %w", err)
		}
	}
	on, err := b.find(v)
	if err != nil {
		return nil, err
	}
	switch {
	case v.Show == "pads":
		return Pads(v.Part, b.Design.Comps[on.comp].Footprint)
	case v.Show != "":
		return b.sheet(ctx, []string{v.Show}, on, largeWidth, largeHeight)
	case on.net != board.NoNet:
		return b.sheet(ctx, []string{"copper", "copper-back", "circuit"}, on, tileWidth, tileHeight)
	case on.comp != board.NoComp:
		return b.sheet(ctx, []string{"photo", "copper", "circuit"}, on, tileWidth, tileHeight)
	}
	return b.sheet(ctx, []string{"photo", "back", "copper", "copper-back"}, on, tileWidth, tileHeight)
}

func (b Board) find(view view) (focus, error) {
	on, ok := focus{board.NoComp, board.NoNet}, true
	if view.Show != "" && !slices.Contains(shows, view.Show) {
		return on, fmt.Errorf("there is nothing to show called %q: use %s", view.Show, strings.Join(shows, ", "))
	}
	if view.Show == "pads" && view.Part == "" {
		return on, errors.New("the pads are those of one part: name it with part")
	}
	if view.Part != "" {
		if on.comp, ok = b.Design.Comp(view.Part); !ok {
			names := make([]string, len(b.Design.Comps))
			for i, c := range b.Design.Comps {
				names[i] = c.Ref
			}
			return on, fmt.Errorf("there is no part %q. There are: %s", view.Part, strings.Join(names, ", "))
		}
	}
	if view.Net != "" {
		if on.net, ok = b.Design.Net(view.Net); !ok {
			names := make([]string, len(b.Design.Nets))
			for i, n := range b.Design.Nets {
				names[i] = n.Name
			}
			return on, fmt.Errorf("there is no net %q. There are: %s", view.Net, strings.Join(names, ", "))
		}
		if view.Show == "photo" || view.Show == "back" || view.Show == "pads" {
			return on, fmt.Errorf("%s does not show nets: use copper, copper-back or circuit", view.Show)
		}
	}
	return on, nil
}

// caption says what a picture shows.
func (b Board) caption(look string, on focus) string {
	out := map[string]string{
		"photo": "front", "back": "back", "copper": "copper in front",
		"copper-back": "copper behind, seen through the board", "circuit": "circuit",
	}[look]
	if on.comp != board.NoComp {
		out += ", " + b.Design.Comps[on.comp].Ref
	}
	if on.net != board.NoNet {
		out += ", net " + b.Design.Nets[on.net].Name
	}
	if o := b.Layout.Outline; look != "circuit" && on.comp == board.NoComp {
		out += ", " + render.Number(o.W) + " x " + render.Number(o.H) + " mm"
	}
	return out
}

// show draws one look.
func (b Board) show(ctx context.Context, look string, on focus, width, height int) (*image.NRGBA, error) {
	view := geom.Box{Hi: geom.Point{b.Layout.Outline.W, b.Layout.Outline.H}}.Grow(1)
	if on.comp != board.NoComp {
		court := b.Layout.Places[on.comp].Box(b.Design.Comps[on.comp].Footprint.Court)
		view = court.Grow(max(1.5, 0.35*max(court.W(), court.H())))
	}
	switch look {
	case "photo", "back":
		return quick(ctx, b, look == "back", on.comp, width, height)
	case "copper":
		return copper(b, board.Top, view, width, height, on).NRGBA, nil
	case "copper-back":
		return copper(b, board.Back, view, width, height, on).NRGBA, nil
	}
	whole := circuit(b)
	drawing, err := drawn(whole, whole.around(on.comp).Grow(1), width, height, on)
	if err != nil {
		return nil, err
	}
	return drawing.NRGBA, nil
}

// around is the box of the group a component is in, or of the whole drawing.
func (p *plan) around(comp int) geom.Box {
	frame := p.box
	for _, m := range p.marks { // a frame comes before what is in it
		if m.Kind == markFrame {
			frame = geom.Box{Lo: m.Points[0], Hi: m.Points[2]}
		} else if m.Comp == comp && comp != board.NoComp {
			return frame
		}
	}
	return p.box
}

const captionHeight = 34

// sheet puts looks side by side, each below its caption.
func (b Board) sheet(ctx context.Context, looks []string, on focus, width, height int) ([]byte, error) {
	across := min(2, len(looks))
	out := image.NewNRGBA(image.Rect(0, 0, across*width, (len(looks)+1)/2*height))
	draw.Draw(out, out.Rect, image.White, image.Point{}, draw.Src)
	places, pictures, errs := make([]image.Rectangle, len(looks)), make([]*image.NRGBA, len(looks)), make([]error, len(looks))
	var wait parallel.Group
	for i, look := range looks {
		r := image.Rect(0, 0, width, height).Add(image.Pt(i%2*width, i/2*height))
		if i == len(looks)-1 {
			r.Max.X = out.Rect.Max.X // the last one takes the rest of its line
		}
		r.Min.Y += captionHeight
		places[i] = r
		wait.Go(func() { pictures[i], errs[i] = b.show(ctx, look, on, r.Dx(), r.Dy()) })
	}
	wait.Wait()
	for i, look := range looks {
		if errs[i] != nil {
			return nil, errs[i]
		}
		draw.Draw(out, places[i], pictures[i], image.Point{}, draw.Src)
		render.Write(out, places[i].Min.X+14, places[i].Min.Y-12, b.caption(look, on))
	}
	return render.PNG(out)
}
