package design

import (
	"context"
	"encoding/base64"
	"fmt"
	"html"
	"net/http"
	"path"
	"regexp"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
)

const maxPicture = 6 << 20

// pictureAttr names the attributes that hold the address of a picture.
var pictureAttr = map[string]string{"img": "src", "input": "src", "source": "src", "video": "poster", "image": "href", "feimage": "href"}

var cssAddress = regexp.MustCompile(`url\(\s*(?:"([^"]*)"|'([^']*)'|([^'"()\s]+))\s*\)`)

// mapStyles puts every style of a file through change: a CSS file, or the style
// elements and attributes of an artboard. line is where the style starts.
func mapStyles(file, content string, change func(css string, line int) string) string {
	switch path.Ext(file) {
	case ".css":
		return change(content, 1)
	case ".html":
		var b strings.Builder
		for _, p := range scan(content) {
			if p.inside == "style" {
				p.raw = change(p.raw, p.line)
			} else if style := p.attr("style"); p.opens() && style != "" {
				if changed := change(style, p.line); changed != style {
					p.raw = setAttr(p.raw, "style", changed)
				}
			}
			b.WriteString(p.raw)
		}
		return b.String()
	}
	return content
}

// mapPictures puts every address of a picture in a file through change.
func mapPictures(file, content string, change func(address string, line int) string) string {
	content = mapStyles(file, content, func(css string, line int) string {
		var b strings.Builder
		done := 0
		for _, m := range cssAddress.FindAllStringSubmatchIndex(css, -1) {
			if strings.HasSuffix(strings.TrimSpace(css[:m[0]]), "@import") {
				continue // a style, not a picture
			}
			for group := 2; group < 8; group += 2 {
				if m[group] < 0 {
					continue
				}
				address := css[m[group]:m[group+1]]
				if changed := change(address, line+strings.Count(css[:m[0]], "\n")); changed != address {
					b.WriteString(css[done:m[0]] + `url("` + changed + `")`)
					done = m[1]
				}
			}
		}
		return b.String() + css[done:]
	})
	if path.Ext(file) != ".html" {
		return content
	}
	var b strings.Builder
	for _, p := range scan(content) {
		if name := pictureAttr[p.name]; p.opens() && name != "" && p.attr(name) != "" {
			if changed := change(p.attr(name), p.line); changed != p.attr(name) {
				p.raw = setAttr(p.raw, name, changed)
			}
		}
		b.WriteString(p.raw)
	}
	return b.String()
}

// setAttr changes the value of an attribute in a tag and leaves the rest of the
// tag as it was written.
func setAttr(raw, name, value string) string {
	at := regexp.MustCompile(`(?i)\s` + name + `\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)`).FindStringSubmatchIndex(raw)
	if at == nil {
		return raw
	}
	return raw[:at[2]] + `"` + html.EscapeString(value) + `"` + raw[at[3]:]
}

func outside(address string) bool {
	return strings.HasPrefix(address, "http:") || strings.HasPrefix(address, "https:") || strings.HasPrefix(address, "//")
}

// inside addresses need no file: data in the source and parts of the same page.
func inPage(address string) bool {
	return address == "" || address[0] == '#' || strings.HasPrefix(address, "data:")
}

// load reads a picture as a data address.
func (m *Module) load(ctx context.Context, userID int64, files canvas.Files, address string) (string, error) {
	if outside(address) {
		return "", fmt.Errorf("%s is not shown: a design has no network. Save the picture first and use the path it is saved under", address)
	}
	if drawing, ok := files[strings.TrimPrefix(address, "./")]; ok {
		if path.Ext(address) != ".svg" {
			return "", fmt.Errorf("%s is not a picture", address)
		}
		return dataAddress("image/svg+xml", []byte(drawing)), nil
	}
	content, err := m.images.Read(ctx, userID, address)
	if err != nil {
		return "", fmt.Errorf("the picture %s was not found: %w", address, err)
	}
	if len(content) > maxPicture {
		return "", fmt.Errorf("the picture %s has %.1f MB, which is too much: at most %d MB", address, float64(len(content))/(1<<20), maxPicture>>20)
	}
	kind := http.DetectContentType(content)
	if strings.Contains(string(content[:min(len(content), 1000)]), "<svg") {
		kind = "image/svg+xml"
	}
	if !strings.HasPrefix(kind, "image/") {
		return "", fmt.Errorf("%s is not a picture", address)
	}
	return dataAddress(kind, content), nil
}

func dataAddress(kind string, content []byte) string {
	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(content)
}

// Adopt copies the pictures a design names in the workspace, so that they stay
// as they are now.
func (m *Module) Adopt(ctx context.Context, userID int64, files canvas.Files) canvas.Files {
	out := make(canvas.Files, len(files))
	for name, content := range files {
		out[name] = mapPictures(name, content, func(address string, _ int) string {
			if _, own := files[strings.TrimPrefix(address, "./")]; own || inPage(address) || outside(address) {
				return address
			}
			kept, err := m.images.Keep(ctx, userID, address)
			if err != nil {
				return address // Build says what is wrong with it
			}
			return kept
		})
	}
	return out
}
