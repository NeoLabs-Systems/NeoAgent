package design

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"golang.org/x/net/html"
)

const (
	mainFile     = "index.html"
	defaultWidth = 1280
	pixelsPerMM  = 96 / 25.4
	minSide      = 16
	maxSide      = 8000
)

// artboard is one page of a design, a file of its own.
type artboard struct {
	file, name string
	size       string  // as it was written
	width      float64 // in CSS pixels
	height     float64 // 0 when it follows the content
	paper      bool    // measured in millimetres
}

var boardSize = regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*x\s*(\d+(?:\.\d+)?|auto)\s*(px|mm)?$`)

// readArtboards finds the artboards, in the order of their file names.
func readArtboards(files canvas.Files) ([]artboard, error) {
	var boards []artboard
	names := map[string]bool{}
	for _, file := range slices.Sorted(maps.Keys(files)) {
		if path.Ext(file) != ".html" {
			continue
		}
		b, err := readArtboard(file, files[file])
		if err != nil {
			return nil, err
		}
		if b.name == "" || names[b.name] {
			b.name = strings.TrimSpace(b.name + " " + strings.TrimSuffix(file, ".html"))
		}
		names[b.name] = true
		boards = append(boards, b)
	}
	if len(boards) == 0 {
		return nil, &canvas.SourceError{Message: "there is no artboard yet: add an .html file, such as " + mainFile}
	}
	return boards, nil
}

func readArtboard(file, source string) (artboard, error) {
	b := artboard{file: file, size: fmt.Sprintf("%dxauto", defaultWidth), width: defaultWidth}
	for _, p := range scan(source) {
		if p.inside == "title" {
			b.name = strings.Join(strings.Fields(html.UnescapeString(p.raw)), " ")
		}
		if p.name != "meta" || p.attr("name") != "artboard" {
			continue
		}
		b.size = strings.TrimSpace(p.attr("content"))
		m := boardSize.FindStringSubmatch(strings.ToLower(b.size))
		if m == nil {
			return b, &canvas.SourceError{
				Message: fmt.Sprintf("%q is no size for an artboard", b.size), Where: at(file, p.line), Line: strings.TrimSpace(p.raw),
				Hint: `Write it like "1080x1350", "210x297mm" or "1440xauto" when the height follows the content.`,
			}
		}
		unit := 1.0
		if b.paper = m[3] == "mm"; b.paper {
			unit = pixelsPerMM
		}
		b.width, b.height = number(m[1])*unit, number(m[2])*unit
		if b.width < minSide || b.width > maxSide || b.height > maxSide || (m[2] != "auto" && b.height < minSide) {
			return b, &canvas.SourceError{Message: fmt.Sprintf("an artboard has sides of %d to %d pixels, not %s", minSide, maxSide, b.size), Where: at(file, p.line)}
		}
	}
	return b, nil
}

// number reads a matched number; "auto" is 0.
func number(s string) float64 {
	n, _ := strconv.ParseFloat(s, 64)
	return n
}

func at(file string, line int) string { return file + ":" + strconv.Itoa(line) }

// board finds an artboard by its name or file.
func (d *design) board(name string) (artboard, error) {
	var known []string
	for _, b := range d.boards {
		if name == b.name || name == b.file {
			return b, nil
		}
		known = append(known, b.file)
	}
	return artboard{}, &canvas.SourceError{Message: fmt.Sprintf("there is no artboard %q. There are: %s", name, strings.Join(known, ", "))}
}

// piece is a tag, a text or something else of an HTML source, as it was written.
type piece struct {
	kind  html.TokenType
	raw   string
	line  int
	name  string // of a tag
	attrs []html.Attribute
	// inside is the element whose content is not markup, such as "style".
	inside string
	// text counts the texts a person can read, from 1; it is 0 for all else.
	text int
}

func (p piece) attr(name string) string {
	for _, a := range p.attrs {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func (p piece) opens() bool {
	return p.kind == html.StartTagToken || p.kind == html.SelfClosingTagToken
}

// plain are elements whose content the browser does not read as markup.
var plain = map[string]bool{"script": true, "style": true, "title": true, "textarea": true, "iframe": true, "noscript": true, "xmp": true, "noembed": true, "noframes": true}

// scan takes a source apart. Put together again, the pieces are the source.
func scan(source string) []piece {
	var out []piece
	line, texts, inside := 1, 0, ""
	z := html.NewTokenizer(strings.NewReader(source))
	for kind := z.Next(); kind != html.ErrorToken; kind = z.Next() {
		p := piece{kind: kind, raw: string(z.Raw()), line: line}
		line += strings.Count(p.raw, "\n")
		out = append(out, p)
	}
	for i := range out {
		p := &out[i]
		switch p.kind {
		case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
			p.name, p.attrs = tag(p.raw)
			inside = ""
			if p.kind == html.StartTagToken && plain[p.name] {
				inside = p.name
			}
		case html.TextToken:
			p.inside = inside
			if inside == "" && strings.TrimSpace(p.raw) != "" {
				texts++
				p.text = texts
			}
		}
	}
	return out
}

func tag(raw string) (string, []html.Attribute) {
	z := html.NewTokenizer(strings.NewReader(raw))
	z.Next()
	t := z.Token()
	return t.Data, t.Attr
}
