package design

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
)

const logo = "\x89PNG\r\n\x1a\nlogo"

// shelf holds the pictures of a user, those in the workspace without a slash.
type shelf map[string]string

func (s shelf) Read(_ context.Context, _ int64, path string) ([]byte, error) {
	if content, ok := s[path]; ok {
		return []byte(content), nil
	}
	return nil, errors.New("no such file")
}

func (s shelf) Keep(_ context.Context, _ int64, path string) (string, error) {
	if strings.HasPrefix(path, "/kept/") {
		return path, nil
	}
	content, ok := s[path]
	if !ok {
		return "", errors.New("no such file")
	}
	s["/kept/"+path] = content
	return "/kept/" + path, nil
}

func build(t *testing.T, files canvas.Files, values canvas.Values) *canvas.Result {
	t.Helper()
	r, err := New(shelf{"/kept/logo.png": logo}, nil).Build(t.Context(), canvas.Source{UserID: 1, Files: files, Values: values})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func asset(r *canvas.Result, name string) string { return string(r.Assets[name].Content) }

func TestArtboardsKeepTheirOrderNamesAndSizes(t *testing.T) {
	t.Parallel()
	r := build(t, canvas.Files{
		"b.html": `<title>Card &amp; back</title><meta name="artboard" content="85x55mm"><p>x`,
		"a.html": `<title>Page</title><p>x`,
		"c.html": `<title>Page</title><meta name="artboard" content="390xauto"><p>x`,
		"s.css":  "p{}",
	}, nil)
	raw, _ := json.Marshal(r.Scene)
	var scene struct{ Parts []sceneBoard }
	_ = json.Unmarshal(raw, &scene)
	if len(scene.Parts) != 3 {
		t.Fatalf("%d artboards", len(scene.Parts))
	}
	for i, want := range []sceneBoard{
		{Name: "Page", File: "a.html", Width: 1280, Height: 800, Follows: true},
		{Name: "Card & back", File: "b.html", Width: 85 * pixelsPerMM, Height: 55 * pixelsPerMM},
		{Name: "Page c", File: "c.html", Width: 390, Height: 844, Follows: true},
	} {
		got := scene.Parts[i]
		got.Asset, got.Look = "", ""
		if got != want {
			t.Errorf("artboard %d is %+v, wanted %+v", i, got, want)
		}
	}
	for source, says := range map[string]string{
		`<meta name="artboard" content="huge">`:        `a.html:2: "huge" is no size for an artboard`,
		`<meta name="artboard" content="99999x100">`:   "sides of 16 to 8000 pixels",
		`<meta name="artboard" content="100x99999mm">`: "sides of 16 to 8000 pixels",
	} {
		_, err := New(shelf{}, nil).Build(t.Context(), canvas.Source{Files: canvas.Files{"a.html": "<title>x</title>\n" + source}})
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: %v", source, err)
		}
	}
	if _, err := New(shelf{}, nil).Build(t.Context(), canvas.Source{Files: canvas.Files{"a.css": ""}}); err == nil {
		t.Error("a design without an artboard was built")
	}
}

func TestAPageBringsEverythingAlong(t *testing.T) {
	t.Parallel()
	r := build(t, canvas.Files{
		"index.html": `<html lang="en"><head><link rel="stylesheet" href="style.css"><script src="app.js"></script></head>
<body><img src="/kept/logo.png" alt="Logo"><div style="background: url('mark.svg')"></div></body></html>`,
		"style.css": `body { font-family: "Instrument Serif" } h1 { background: url(/kept/logo.png) } .winter { color: red }`,
		"app.js":    `console.log("</script>")`,
		"mark.svg":  `<svg xmlns="http://www.w3.org/2000/svg"/>`,
	}, nil)
	page := asset(r, "index.html")
	for _, want := range []string{`<html lang="en">`, `src="data:image/png;base64,`, `url("data:image/png;base64,`, `data:image/svg+xml;base64,`, `font-family:"Instrument Serif"`, `console.log("<\/script>")`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has no %s", want)
		}
	}
	if strings.Contains(page, `font-family:"Inter"`) {
		t.Error("a font that is not used came along")
	}
	if left := regexp.MustCompile(`(src|href)="[^d][^"]*"`).FindString(page); left != "" {
		t.Errorf("the page still asks for %s", left)
	}
	if policy := r.Assets["index.html"].Policy; !strings.HasPrefix(policy, "sandbox allow-scripts;") || !strings.Contains(policy, "default-src 'none'") {
		t.Errorf("the page runs under %q", policy)
	}
	if len(r.Findings) != 0 {
		t.Errorf("findings: %v", r.Findings)
	}
}

func TestWhatAPageCannotGetIsFound(t *testing.T) {
	t.Parallel()
	r := build(t, canvas.Files{
		"index.html": "<link rel=stylesheet href=\"https://fonts.example/css\">\n<script src=\"gone.js\"></script>\n<img src=\"gone.png\"><img src=\"gone.png\">\n<p>{{nobody}}</p>\n<img src=\"https://example.org/a.png\">",
		"style.css":  "a{}\n@import url(https://fonts.example/css);",
	}, nil)
	var got []string
	for _, f := range r.Findings {
		got = append(got, f.Where+" "+f.Text[:12])
	}
	slices.Sort(got)
	want := []string{"index.html:1 https://font", "index.html:2 there is no ", "index.html:3 the picture ", "index.html:4 {{nobody}} s", "index.html:5 https://exam", "style.css:2 @import does"}
	if !slices.Equal(got, want) {
		t.Errorf("found %q", got)
	}
}

func TestControlsReachThePage(t *testing.T) {
	t.Parallel()
	files := canvas.Files{
		"index.html": `<html><title>{{price}}</title><style>p{color:var(--ink)}</style><p>from {{price}}</p>`,
		"controls.json": `[{"name": "ink", "value": "#112233"}, {"name": "price", "label": "Price", "value": "12 €"},
 {"name": "size", "value": 40, "min": 10, "max": 60, "unit": "px"}, {"name": "side", "value": "left", "options": ["left", "right"]}, {"name": "grain", "value": true}]`,
	}
	before := build(t, files, nil)
	var kinds []string
	for _, c := range before.Controls {
		kinds = append(kinds, c.Type)
	}
	if want := []string{"color", "text", "number", "choice", "switch"}; !slices.Equal(kinds, want) {
		t.Errorf("the controls are %v", kinds)
	}
	after := build(t, files, canvas.Values{"ink": "red; }", "price": `<b>"9"</b>`, "size": 99.0, "side": "right", "grain": false})
	page := asset(after, "index.html")
	for _, want := range []string{"--ink:#112233;", "--size:60px;", "--side:right;", "--grain:0;", `data-side="right"`, `data-grain="false"`, "from &lt;b&gt;&#34;9&#34;&lt;/b&gt;", `--price:"\3c b>\"9\"\3c /b>";`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has no %s", want)
		}
	}
	look := func(r *canvas.Result) string { return r.Scene.(map[string]any)["parts"].([]sceneBoard)[0].Look }
	if look(before) == look(after) {
		t.Error("a new text in the page went unnoticed")
	}
	if look(before) != look(build(t, files, canvas.Values{"ink": "#445566", "size": 20.0})) {
		t.Error("a page is loaded again although only its settings changed")
	}
}

func TestMistakesInControlsAreExplained(t *testing.T) {
	t.Parallel()
	for source, says := range map[string]string{
		"[\n{\"name\": \"a\", \"valeu\": 1}]":                    `controls.json:2: json: unknown field "valeu"`,
		`[{"name": "Big Size", "value": 1}]`:                     `control "Big Size": a name has small letters`,
		`[{"name": "a", "value": "x", "options": ["y"]}]`:        "its value is not one of its options",
		`[{"name": "a", "value": 1}, {"name": "a", "value": 2}]`: `there are two controls named "a"`,
		`[{"name": "a", "value": null}]`:                         "the value is a number",
	} {
		_, err := New(shelf{}, nil).Build(t.Context(), canvas.Source{Files: canvas.Files{"index.html": "x", controlsFile: source}})
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: %v", source, err)
		}
	}
}

func TestTheUserTypesIntoAText(t *testing.T) {
	t.Parallel()
	source := "<title>No</title>\n<h1 class=\"a\">\n  Hello <em>dear</em> world</h1><script>let x = '<p>';</script><p>{{price}}</p>"
	m, files := New(shelf{}, nil), canvas.Files{"index.html": source}
	edit := func(text int, value string) (canvas.Files, error) {
		raw, _ := json.Marshal(map[string]any{"file": "index.html", "text": text, "value": value})
		return m.HandEdit(maps.Clone(files), raw)
	}
	got, err := edit(3, "Mars & moon\n<b>")
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(source, " world<", " Mars &amp; moon<br>&lt;b&gt;<", 1); got["index.html"] != want {
		t.Errorf("the file became %q", got["index.html"])
	}
	if got, _ := edit(1, "Bye"); !strings.Contains(got["index.html"], "\n  Bye <em>") {
		t.Errorf("the space around a text went away: %q", got["index.html"])
	}
	if _, err := edit(4, "1 €"); err == nil || !strings.Contains(err.Error(), "the control price") {
		t.Errorf("a text of a control: %v", err)
	}
	if _, err := edit(9, "x"); err == nil {
		t.Error("a text that is not there was changed")
	}
	page := asset(build(t, files, nil), "index.html")
	if !strings.Contains(page, "<!--text 3--> world") || !strings.Contains(page, `<h1 data-at="2" class="a">`) {
		t.Error("the page does not say where its texts and elements come from")
	}
}

func TestPicturesOfTheWorkspaceAreKept(t *testing.T) {
	t.Parallel()
	home := shelf{"photo.png": logo}
	got := New(home, nil).Adopt(t.Context(), 1, canvas.Files{
		"index.html": `<img  alt="x" src='photo.png'><img src="lost.png"><img src="mark.svg"><img src="data:image/png;base64,AA"><a href="photo.png">`,
		"mark.svg":   "<svg/>",
		"style.css":  "a { background: url( photo.png ) } b { background: url(#grain) }",
	})
	if want := `<img  alt="x" src="/kept/photo.png"><img src="lost.png"><img src="mark.svg"><img src="data:image/png;base64,AA"><a href="photo.png">`; got["index.html"] != want {
		t.Errorf("the page became %s", got["index.html"])
	}
	if want := `a { background: url("/kept/photo.png") } b { background: url(#grain) }`; got["style.css"] != want {
		t.Errorf("the style became %s", got["style.css"])
	}
	if home["/kept/photo.png"] != logo {
		t.Error("there is no copy")
	}
}

func TestExportedPagesStandAlone(t *testing.T) {
	t.Parallel()
	m := New(shelf{}, nil)
	files := canvas.Files{"a.html": `<title>One</title><p>first</p><a href="b.html">on</a>`, "b.html": `<title>Two</title><p style="height:100vh">second</p>`}
	src := canvas.Source{Files: files}
	built := build(t, files, nil)
	save := func(part string) string {
		out, err := m.Export(t.Context(), src, built, canvas.ExportRequest{Format: "html", Part: part})
		if err != nil {
			t.Fatal(err)
		}
		return string(out.Content)
	}
	one := save("Two")
	if !strings.Contains(one, "second") || strings.Contains(one, "first") || strings.Contains(one, "data-at") || strings.Contains(one, "<!--text") || !strings.Contains(one, "height:100vh") {
		t.Errorf("one page alone is %s", one)
	}
	if all := save(""); !strings.Contains(all, "class Player") || !strings.Contains(all, "first") || !strings.Contains(all, "second") || strings.Contains(all, "import ") {
		t.Error("the file does not hold all pages and what shows them")
	}
	if _, err := m.Export(t.Context(), src, built, canvas.ExportRequest{Format: "html", Part: "Three"}); err == nil || !strings.Contains(err.Error(), "a.html, b.html") {
		t.Errorf("an unknown part: %v", err)
	}
}

func TestTheGuideIsTrue(t *testing.T) {
	t.Parallel()
	for _, name := range fontNames() {
		if !strings.Contains(guide, name) {
			t.Errorf("the guide does not name the font %s", name)
		}
	}
	files := canvas.Files{}
	for _, block := range regexp.MustCompile("(?s)```(html|json)\n(.*?)```").FindAllStringSubmatch(guide, -1) {
		files[map[string]string{"html": mainFile, "json": controlsFile}[block[1]]] = block[2]
	}
	files["style.css"] = "p{}"
	if r := build(t, files, nil); len(r.Findings) > 0 || len(r.Controls) < 5 {
		t.Errorf("the example of the guide has findings: %v", r.Findings)
	}
	for _, view := range regexp.MustCompile("`(\\{\"[^`]*\\})`").FindAllStringSubmatch(guide, -1) {
		if _, err := readView(json.RawMessage(view[1])); err != nil {
			t.Errorf("the guide shows a view that is not understood: %v", err)
		}
	}
	if _, err := readView(json.RawMessage(`{"zoom": 2}`)); err == nil {
		t.Error("an unknown word in a view went unnoticed")
	}
	if _, err := fs.Stat(New(shelf{}, nil).Viewer(), "viewer.js"); err != nil {
		t.Error(err)
	}
}

// TestDraftsShowThePageSoFar cuts a page off anywhere.
func TestDraftsShowThePageSoFar(t *testing.T) {
	t.Parallel()
	whole := `<title>Card</title><meta name="artboard" content="400x300"><style>h1{color:red}</style><h1 class="big">Hello</h1><img src="logo.png"><p>World`
	shown := func(page string) string {
		r, err := New(shelf{}, nil).Build(t.Context(), canvas.Source{Files: canvas.Files{"index.html": page}, Draft: true})
		if err != nil {
			return ""
		}
		return asset(r, "index.html")
	}
	for i := range whole {
		if page := shown(whole[:i]); strings.Contains(page, `class="bi<`) || strings.HasSuffix(page, `<h1 class`) {
			t.Errorf("half a tag is shown of %q: %s", whole[:i], page)
		}
	}
	if page := shown(whole[:strings.Index(whole, "lo</h1>")]); !strings.Contains(page, "Hel") {
		t.Errorf("the text that is there is missing: %s", page)
	}
}
