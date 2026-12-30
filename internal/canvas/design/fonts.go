package design

import (
	"embed"
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

//go:embed fonts
var fontFiles embed.FS

// font is a family every canvas has, whatever device shows it. All of them are
// under the SIL Open Font License, see fonts/OFL.txt.
type font struct {
	family string
	faces  []face
	used   *regexp.Regexp
}

type face struct{ file, style, weight, width string }

var fonts = []font{
	family("Anton", face{file: "anton", weight: "400"}),
	family("Archivo", face{file: "archivo", weight: "100 900", width: "62% 125%"}),
	family("Bricolage Grotesque", face{file: "bricolage-grotesque", weight: "200 800"}),
	family("Caveat", face{file: "caveat", weight: "400 700"}),
	family("Fraunces", face{file: "fraunces", weight: "100 900"}, face{file: "fraunces-italic", style: "italic", weight: "100 900"}),
	family("Instrument Sans", face{file: "instrument-sans", weight: "400 700"}, face{file: "instrument-sans-italic", style: "italic", weight: "400 700"}),
	family("Instrument Serif", face{file: "instrument-serif", weight: "400"}, face{file: "instrument-serif-italic", style: "italic", weight: "400"}),
	family("Inter", face{file: "inter", weight: "100 900"}),
	family("JetBrains Mono", face{file: "jetbrains-mono", weight: "100 800"}),
	family("Newsreader", face{file: "newsreader", weight: "200 800"}, face{file: "newsreader-italic", style: "italic", weight: "200 800"}),
	family("Schibsted Grotesk", face{file: "schibsted-grotesk", weight: "400 900"}),
}

func family(name string, faces ...face) font {
	return font{family: name, faces: faces, used: regexp.MustCompile(`(?i)(?:^|[^a-z-])` + name + `(?:[^a-z-]|$)`)}
}

func fontNames() []string {
	out := make([]string, len(fonts))
	for i, f := range fonts {
		out[i] = f.family
	}
	return out
}

// rules are the @font-face rules of a family, with the font in them.
var rules = sync.OnceValue(func() map[string]string {
	out := map[string]string{}
	for _, f := range fonts {
		var b strings.Builder
		for _, c := range f.faces {
			content := mustRead(fontFiles, "fonts/"+c.file+".woff2")
			style, width := "normal", ""
			if c.style != "" {
				style = c.style
			}
			if c.width != "" {
				width = "font-stretch:" + c.width + ";"
			}
			fmt.Fprintf(&b, `@font-face{font-family:"%s";font-style:%s;font-weight:%s;%ssrc:url(data:font/woff2;base64,%s) format("woff2")}`+"\n",
				f.family, style, c.weight, width, base64.StdEncoding.EncodeToString([]byte(content)))
		}
		out[f.family] = b.String()
	}
	return out
})

// fontRules are the rules for the families that a style names.
func fontRules(css string) string {
	var b strings.Builder
	for _, f := range fonts {
		if f.used.MatchString(css) {
			b.WriteString(rules()[f.family])
		}
	}
	return b.String()
}
