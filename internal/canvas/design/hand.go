package design

import (
	"encoding/json"
	"fmt"
	"html"
	"path"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
)

// HandEdit changes a text that the user typed into on the stage.
func (m *Module) HandEdit(files canvas.Files, edit json.RawMessage) (canvas.Files, error) {
	var want struct {
		File  string `json:"file"`
		Text  int    `json:"text"` // which text of the file, from 1
		Value string `json:"value"`
	}
	if err := json.Unmarshal(edit, &want); err != nil {
		return nil, err
	}
	var b strings.Builder
	changed := false
	if path.Ext(want.File) == ".html" && want.Text > 0 {
		for _, p := range scan(files[want.File]) {
			if p.text == want.Text {
				if name := placeholder.FindString(p.raw); name != "" {
					return nil, &canvas.SourceError{Message: fmt.Sprintf("this text comes from the control %s, change it there", strings.Trim(name, "{} "))}
				}
				p.raw, changed = retype(p.raw, want.Value), true
			}
			b.WriteString(p.raw)
		}
	}
	if !changed {
		return nil, &canvas.SourceError{Message: "this text comes from the script of the page, the agent can change it"}
	}
	files[want.File] = b.String()
	return files, nil
}

// retype puts a new text in place of an old one and keeps the space around it.
func retype(old, text string) string {
	inner := strings.TrimSpace(old)
	before, after, _ := strings.Cut(old, inner)
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n")), "\n")
	for i, line := range lines {
		lines[i] = html.EscapeString(line)
	}
	return before + strings.Join(lines, "<br>") + after
}
