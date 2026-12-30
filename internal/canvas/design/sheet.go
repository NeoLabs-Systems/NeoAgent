package design

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
)

const (
	// pictureSide is as much as a model takes in of a picture.
	pictureSide  = 1600
	maxFindings  = 24
	paperScale   = 300.0 / 96 // print shops ask for 300 dots per inch
	smallestSide = 1080       // of a saved picture, so that it is sharp on a phone
)

// plan is what page/sheet.js is told to do.
type plan struct {
	Way    string      `json:"way"`
	Window [2]int      `json:"window"`
	Boards []planBoard `json:"boards"`
	Area   []float64   `json:"area,omitempty"`
	Click  []string    `json:"click,omitempty"`
	// Fonts are the families there are; with them the artboards are looked
	// through for mistakes.
	Fonts []string `json:"fonts,omitempty"`
}

type planBoard struct {
	File    string  `json:"file"`
	Page    string  `json:"page"`
	Width   float64 `json:"width"`
	Height  float64 `json:"height"`
	Follows bool    `json:"follows,omitempty"`
}

// found is what page/sheet.js leaves behind.
type found struct {
	Used   [2]float64 `json:"used"`
	Missed []string   `json:"missed"`
	Boards []struct {
		Height   float64 `json:"height"`
		Findings []struct {
			Kind  string `json:"kind"`
			Text  string `json:"text"`
			Line  int    `json:"line"`
			where string
		} `json:"findings"`
	} `json:"boards"`
}

const sheetStyle = `body{margin:0;background:#e9e7e1}div{overflow:hidden}iframe{border:0;display:block;transform-origin:0 0}` +
	`p{margin:0;font:600 14px/18px sans-serif;color:#44483f;white-space:nowrap}`

// sheet draws artboards in a browser. scale is how many pixels one of theirs
// becomes, and 0 asks for a PDF.
func (m *Module) sheet(ctx context.Context, userID int64, d *design, boards []artboard, p plan, scale float64) ([]byte, *found, error) {
	req := guestproto.RenderRequest{Files: map[string]string{}, Open: "sheet.html", Width: p.Window[0], Height: p.Window[1], Scale: scale, PDF: scale == 0}
	pages := make([]page, len(boards))
	for i, b := range boards {
		file := fmt.Sprintf("board-%d.html", i)
		pages[i] = d.compose(b, checked)
		req.Files[file] = pages[i].html
		p.Boards = append(p.Boards, planBoard{File: b.file, Page: file, Width: b.width, Height: b.stage(), Follows: b.height == 0})
	}
	told, err := json.Marshal(p) // which writes < as \u003c, so that it cannot end the script
	if err != nil {
		return nil, nil, err
	}
	req.Files[req.Open] = `<!doctype html><meta charset="utf-8"><style>` + sheetStyle + `</style><script id="plan" type="application/json">` + string(told) +
		`</script><script id="found" type="application/json"></script><body><script type="module">` + viewerFile("layout.js") + pageFile("sheet.js") + `</script>`
	drawn, err := m.draw(ctx, userID, req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, nil, ctx.Err()
		}
		return nil, nil, &canvas.SourceError{Message: "the design could not be drawn: " + err.Error()}
	}
	if req.PDF {
		return drawn.Content, nil, nil
	}
	_, after, _ := strings.Cut(drawn.Page, `<script id="found" type="application/json">`)
	left, _, _ := strings.Cut(after, "</script>")
	var f found
	if err := json.Unmarshal([]byte(left), &f); err != nil {
		return nil, nil, &canvas.SourceError{Message: "the design was not ready in time to be drawn: look for a script that never ends"}
	}
	f.sources(boards, pages)
	return drawn.Content, &f, nil
}

// sources turns the lines the browser counts into places of the sources.
func (f *found) sources(boards []artboard, pages []page) {
	for i, b := range f.Boards {
		for k := range b.Findings {
			x := &b.Findings[k]
			switch {
			case x.Kind == "script":
				x.where = cmp.Or(pages[i].source(x.Line), boards[i].file)
			case x.Line > 0:
				x.where = at(boards[i].file, x.Line)
			default:
				x.where = boards[i].file
			}
		}
	}
}

// stage is the height an artboard is shown at before its content is known, and
// what 100vh means there: that of a phone or of a computer screen.
func (b artboard) stage() float64 {
	switch {
	case b.height > 0:
		return b.height
	case b.width <= 600:
		return math.Round(b.width * 844 / 390)
	}
	return math.Round(b.width * 0.625)
}

// view is what the agent can ask to see, see guide.md.
type view struct {
	Artboard string    `json:"artboard"`
	Area     []float64 `json:"area"`
	Width    float64   `json:"width"`
	Click    []string  `json:"click"`
}

func readView(raw json.RawMessage) (view, error) {
	var v view
	if len(raw) == 0 {
		return v, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return v, &canvas.SourceError{Message: "the view is not understood: " + err.Error(), Hint: `It has artboard, area, width and click, such as {"artboard": "index.html", "area": [0, 0, 600, 400]}.`}
	}
	switch {
	case len(v.Area) != 0 && (len(v.Area) != 4 || v.Area[2] < 1 || v.Area[3] < 1):
		return v, &canvas.SourceError{Message: "area is [left, top, width, height] in pixels of the artboard"}
	case v.Width != 0 && (v.Width < minSide || v.Width > maxSide):
		return v, &canvas.SourceError{Message: fmt.Sprintf("width is %d to %d pixels", minSide, maxSide)}
	}
	return v, nil
}

// picture shows all artboards, or what view asks for.
func (m *Module) picture(ctx context.Context, userID int64, d *design, raw json.RawMessage) (*canvas.Picture, error) {
	v, err := readView(raw)
	if err != nil {
		return nil, err
	}
	p, boards := plan{Way: "overview", Window: [2]int{pictureSide, pictureSide}, Area: v.Area, Click: v.Click, Fonts: fontNames()}, d.boards
	if v.Artboard != "" || len(v.Area) > 0 || v.Width > 0 || len(v.Click) > 0 || len(boards) == 1 {
		one, err := d.board(cmp.Or(v.Artboard, boards[0].file))
		if err != nil {
			return nil, err
		}
		if v.Width > 0 {
			one.width = v.Width
		}
		p.Way, boards = "one", []artboard{one}
	}
	content, f, err := m.sheet(ctx, userID, d, boards, p, 1)
	if err != nil {
		return nil, err
	}
	if len(f.Missed) > 0 {
		return nil, &canvas.SourceError{Message: "nothing to click on: " + strings.Join(f.Missed, ", ")}
	}
	content, err = crop(content, f.Used)
	return &canvas.Picture{PNG: content, Findings: f.findings()}, err
}

// findings are the mistakes in all artboards, the same one only once.
func (f *found) findings() []canvas.Finding {
	var out []canvas.Finding
	seen := map[canvas.Finding]int{}
	for _, b := range f.Boards {
		for _, x := range b.Findings {
			one := canvas.Finding{Kind: x.Kind, Text: x.Text, Where: x.where}
			if i, again := seen[one]; again {
				out[i].Count = max(out[i].Count, 1) + 1
				continue
			}
			if len(out) == maxFindings {
				return append(out, canvas.Finding{Kind: "more", Text: "there is more; it shows once these are done"})
			}
			seen[one] = len(out)
			out = append(out, one)
		}
	}
	return out
}

// crop keeps the used part of a picture.
func crop(content []byte, used [2]float64) ([]byte, error) {
	whole, err := png.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, err
	}
	part := image.Rect(0, 0, int(used[0]+0.01), int(used[1]+0.01)).Intersect(whole.Bounds())
	if part.Empty() {
		return nil, errors.New("the picture is empty")
	}
	if part == whole.Bounds() {
		return content, nil
	}
	out := image.NewRGBA(part)
	draw.Draw(out, part, whole, image.Point{}, draw.Src)
	var b bytes.Buffer
	err = png.Encode(&b, out)
	return b.Bytes(), err
}

// png saves one artboard in full size, or several as one overview.
func (m *Module) png(ctx context.Context, userID int64, d *design, boards []artboard) ([]byte, error) {
	if len(boards) > 1 {
		content, f, err := m.sheet(ctx, userID, d, boards, plan{Way: "overview", Window: [2]int{2 * pictureSide, 2 * pictureSide}}, 1)
		if err != nil {
			return nil, err
		}
		return crop(content, f.Used)
	}
	b := boards[0]
	exact := func(height, scale float64) ([]byte, *found, error) {
		return m.sheet(ctx, userID, d, boards, plan{Way: "exact", Window: [2]int{int(math.Ceil(b.width)), int(math.Ceil(height))}}, scale)
	}
	height := b.stage()
	if b.height == 0 { // the window has to be as high as the content turns out to be
		_, f, err := exact(height, 1)
		if err != nil {
			return nil, err
		}
		height = min(f.Boards[0].Height, 2*maxSide)
	}
	scale := paperScale
	if !b.paper {
		scale = math.Ceil(smallestSide / min(b.width, height))
	}
	scale = max(1, min(scale, 3.2, float64(2*maxSide)/max(b.width, height)))
	content, _, err := exact(height, scale)
	return content, err
}

func (m *Module) pdf(ctx context.Context, userID int64, d *design, boards []artboard) ([]byte, error) {
	content, _, err := m.sheet(ctx, userID, d, boards, plan{Way: "pages", Window: [2]int{pictureSide, pictureSide}}, 0)
	return content, err
}
