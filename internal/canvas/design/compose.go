package design

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"html"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
)

// pagePolicy lets an artboard use what it brings along and nothing else.
const pagePolicy = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; " +
	"font-src data:; media-src data: blob:; base-uri 'none'; form-action 'none'"

// The scripts that run inside an artboard, and those of the sheet around them.
//
//go:embed page
var pageFiles embed.FS

func pageFile(name string) string { return mustRead(pageFiles, "page/"+name) }

// use says what a composed artboard is for.
type use int

const (
	saved   use = iota // a file of its own
	linked             // one of several in a file, whose links lead to the others
	live               // in the canvas, which can talk to it
	checked            // in a picture, looked through for mistakes
)

type page struct {
	html, look string
	scripts    []origin
}

// origin says where the lines of a script in a page come from.
type origin struct {
	from, lines int // in the page
	file        string
	line        int
}

// source finds the place in the sources for a line of the page.
func (p page) source(line int) string {
	for _, o := range p.scripts {
		if line >= o.from && line <= o.from+o.lines {
			return at(o.file, o.line+line-o.from)
		}
	}
	return ""
}

var (
	stylesheetImport = regexp.MustCompile(`@import[^;]*;?`)
	viewportHeight   = regexp.MustCompile(`(\d*\.?\d+)[sld]?vh\b`)
	unmarked         = map[string]bool{"head": true, "meta": true, "link": true, "script": true, "style": true, "title": true, "base": true}
)

// compose makes an artboard one page that needs no other file.
func (d *design) compose(b artboard, how use) page {
	pieces := scan(d.finish(b.file, b, how))
	var root, rest strings.Builder
	head := `<meta charset="utf-8">`
	staged := how == live || how == checked
	if !staged {
		if !slices.ContainsFunc(pieces, func(p piece) bool { return p.name == "meta" && p.attr("name") == "viewport" }) {
			head += `<meta name="viewport" content="width=device-width, initial-scale=1">`
		}
	} else {
		head += `<meta http-equiv="Content-Security-Policy" content="` + pagePolicy + `">`
	}
	if how != saved {
		head += `<script>` + pageFile("frame.js") + `</script>`
	}
	if how == checked {
		head += `<script>` + pageFile("inspect.js") + `</script>`
	}
	rest.WriteString(head + `<style>` + fontRules(d.styles(b)) + `html{print-color-adjust:exact;-webkit-print-color-adjust:exact}</style>`)

	replaced := false // the script around the next text came from a file
	var scripts []origin
	script := func(file string, line int, content string) {
		scripts = append(scripts, origin{strings.Count(rest.String(), "\n"), strings.Count(content, "\n"), file, line})
		rest.WriteString(strings.ReplaceAll(content, "</script", `<\/script`))
	}
	for _, p := range pieces {
		switch {
		case p.name == "html" && p.opens():
			root.WriteString(strings.TrimSuffix(p.raw[len("<html"):], ">"))
		case p.raw != "" && strings.HasPrefix(strings.ToLower(p.raw), "<!doctype"), p.name == "head" && p.opens():
		case p.name == "link":
			if p.attr("rel") == "stylesheet" && d.files[local(p.attr("href"))] != "" {
				rest.WriteString("<style>" + strings.ReplaceAll(d.finish(local(p.attr("href")), b, how), "</style", `<\/style`) + "</style>")
			}
		case p.name == "script" && p.opens() && p.attr("src") != "":
			replaced = true
			kind := ""
			if p.attr("type") != "" {
				kind = ` type="` + html.EscapeString(p.attr("type")) + `"`
			}
			rest.WriteString("<script" + kind + ">")
			script(local(p.attr("src")), 1, d.files[local(p.attr("src"))])
		case p.inside == "script" && replaced:
			replaced = false
		case p.inside == "script":
			script(b.file, p.line, p.raw)
		case p.text > 0:
			if how == live {
				fmt.Fprintf(&rest, "<!--text %d-->", p.text)
			}
			rest.WriteString(fill(p.raw, d.controls, func(string) {}))
		case p.inside == "title":
			rest.WriteString(fill(p.raw, d.controls, func(string) {}))
		case staged && p.opens() && !unmarked[p.name]:
			rest.WriteString(p.raw[:1+len(p.name)] + ` data-at="` + strconv.Itoa(p.line) + `"` + p.raw[1+len(p.name):])
		default:
			rest.WriteString(p.raw)
		}
		if p.name == "script" && !p.opens() {
			replaced = false
		}
	}
	look := sha256.Sum256([]byte(root.String() + rest.String()))
	attributes, variables := d.settingsText()
	start := "<!doctype html>\n<html" + attributes + root.String() + "><style>:root:root{" + stageUnit(b, how) + variables + "}</style>"
	for i := range scripts {
		scripts[i].from += 1 + strings.Count(start, "\n")
	}
	return page{html: start + rest.String(), look: hex.EncodeToString(look[:8]), scripts: scripts}
}

// onStage says whether the frame around an artboard is as high as its content,
// instead of being a window with a height of its own.
func (b artboard) onStage(how use) bool { return b.height == 0 && (how == live || how == checked) }

// stageUnit is what finish takes instead of the unit vh.
func stageUnit(b artboard, how use) string {
	if !b.onStage(how) {
		return ""
	}
	return fmt.Sprintf("--canvas-vh:%gpx;", b.stage()/100)
}

func local(address string) string { return strings.TrimPrefix(address, "./") }

// finish is a file as a page takes it: with its pictures in it and, on the
// stage, with heights that do not grow with the frame around the page.
func (d *design) finish(file string, b artboard, how use) string {
	content := mapStyles(file, d.files[file], func(css string, _ int) string {
		css = stylesheetImport.ReplaceAllString(css, "")
		if b.onStage(how) {
			css = viewportHeight.ReplaceAllString(css, "calc(var(--canvas-vh) * $1)")
		}
		return css
	})
	return mapPictures(file, content, func(address string, _ int) string {
		if data, ok := d.pictures[address]; ok {
			return data
		}
		return address
	})
}

// styles is all CSS an artboard uses, with every option of its controls.
func (d *design) styles(b artboard) string {
	var css strings.Builder
	add := func(file string) {
		mapStyles(file, d.files[file], func(style string, _ int) string { css.WriteString(style + "\n"); return style })
	}
	add(b.file)
	for _, p := range scan(d.files[b.file]) {
		if p.name == "link" {
			add(local(p.attr("href")))
		}
		if family := p.attr("font-family"); family != "" { // of an SVG
			css.WriteString(family + "\n")
		}
	}
	for _, c := range d.controls {
		fmt.Fprintln(&css, append([]any{c.Value}, c.Options...)...)
	}
	return css.String()
}

func (d *design) settingsText() (attributes, variables string) {
	s := settingsOf(d.controls)
	for _, name := range slices.Sorted(maps.Keys(s.Attributes)) {
		attributes += " " + name + `="` + html.EscapeString(s.Attributes[name]) + `"`
	}
	for _, name := range slices.Sorted(maps.Keys(s.Variables)) {
		variables += name + ":" + s.Variables[name] + ";"
	}
	return attributes, variables
}

// collect reads the pictures of a design and finds what its pages cannot get.
func (m *Module) collect(ctx context.Context, userID int64, d *design) ([]canvas.Finding, error) {
	var found []canvas.Finding
	say := func(where, format string, args ...any) {
		found = append(found, canvas.Finding{Kind: "missing", Text: fmt.Sprintf(format, args...), Where: where})
	}
	d.pictures = map[string]string{}
	failed := map[string]bool{}
	for _, file := range slices.Sorted(maps.Keys(d.files)) {
		content := d.files[file]
		mapPictures(file, content, func(address string, line int) string {
			if inPage(address) || d.pictures[address] != "" || failed[address] {
				return address
			}
			data, err := m.load(ctx, userID, d.files, address)
			if err != nil {
				failed[address] = true
				say(at(file, line), "%v", err)
			} else {
				d.pictures[address] = data
			}
			return address
		})
		mapStyles(file, content, func(css string, line int) string {
			for _, hit := range stylesheetImport.FindAllStringIndex(css, -1) {
				say(at(file, line+strings.Count(css[:hit[0]], "\n")), "@import does not work here. These fonts are always there: %s", strings.Join(fontNames(), ", "))
			}
			return css
		})
		if path.Ext(file) != ".html" {
			continue
		}
		for _, p := range scan(content) {
			d.checkPiece(p, func(format string, args ...any) { say(at(file, p.line), format, args...) })
		}
	}
	return found, ctx.Err()
}

func (d *design) checkPiece(p piece, say func(format string, args ...any)) {
	address := ""
	switch {
	case p.text > 0:
		fill(p.raw, d.controls, func(name string) { say("{{%s}} stays as it is: %s has no control of that name", name, controlsFile) })
	case p.name == "script" && p.opens():
		address = p.attr("src")
	case p.name == "link" && p.attr("rel") == "stylesheet":
		address = p.attr("href")
	}
	if address == "" || d.files[local(address)] != "" {
		return
	}
	if outside(address) {
		say("%s is not loaded: a design has no network. These fonts are always there: %s", address, strings.Join(fontNames(), ", "))
		return
	}
	say("there is no file %s", address)
}
