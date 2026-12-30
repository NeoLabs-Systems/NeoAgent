package design

import (
	"encoding/json"
	"html"
)

// export makes one HTML file: the page itself, or several to go through.
func (d *design) export(boards []artboard) []byte {
	if len(boards) == 1 {
		return []byte(d.compose(boards[0], saved).html)
	}
	type sheet struct {
		sceneBoard
		HTML string `json:"html"`
	}
	sheets := make([]sheet, len(boards))
	for i, b := range boards {
		sheets[i] = sheet{sceneBoard: sceneOf(b), HTML: d.compose(b, linked).html}
	}
	told, err := json.Marshal(sheets) // which writes < as \u003c, so that it cannot end the script
	if err != nil {
		panic("design: " + err.Error()) // there is nothing in it that could fail
	}
	return []byte(`<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>` +
		html.EscapeString(boards[0].name) + `</title><style>` + viewerFile("player.css") + `</style></head><body><main class="playing"></main>` +
		`<script id="boards" type="application/json">` + string(told) + `</script><script type="module">` + viewerFile("player.js") + `
new Player(document.querySelector("main"), JSON.parse(document.getElementById("boards").textContent), {
  load: (frame, board) => { frame.srcdoc = board.html; },
  outside: (address) => open(address, "_blank", "noopener"),
}).go(0);
</script></body></html>`)
}
