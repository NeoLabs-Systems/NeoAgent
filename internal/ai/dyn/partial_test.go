package dyn

import (
	"encoding/json"
	"testing"
)

func TestPartial(t *testing.T) {
	for text, want := range map[string]string{
		`{`:                           `{}`,
		`{"id": "c1", "fil`:           `{"id":"c1"}`,
		`{"id": "c1", "files": `:      `{"id":"c1"}`,
		`{"files": {"a.js": "box(1`:   `{"files":{"a.js":"box(1"}}`,
		`{"files": {"a.js": "a\nb\`:   `{"files":{"a.js":"a\nb"}}`,
		`{"files": {"a.js": "a\u00e`:  `{"files":{"a.js":"a"}}`,
		`{"files": {"a.js": "a\u00e4`: `{"files":{"a.js":"aä"}}`,
		`{"files": {"a.js": "\"}{`:    `{"files":{"a.js":"\"}{"}}`,
		`{"files": {"a.js": "x"}, "n`: `{"files":{"a.js":"x"}}`,
		`{"values": {"a": 1, "b": 23`: `{"values":{"a":1}}`,
		`{"values": {"a": tr`:         `{"values":{}}`,
		`{"edits": [{"old": "a", "new": "b"}, {"old": "c", "new": "d`: `{"edits":[{"new":"b","old":"a"}]}`,
		`{"edits": [{"at": {"x": 1}`:                                  `{"edits":[]}`,
		`{"list": ["a", "b`:                                           `{"list":["a"]}`,
		`{"list": [1, 2`:                                              `{"list":[1]}`,
		` {"a": [], "b": {}, "c": 1} `:                                `{"a":[],"b":{},"c":1}`,
	} {
		got, ok := Partial(text)
		if raw, _ := json.Marshal(got); !ok || string(raw) != want {
			t.Errorf("%s\nis %s, want %s", text, raw, want)
		}
	}
	for _, text := range []string{``, `[`, `"a`, `{]`} {
		if got, ok := Partial(text); ok {
			t.Errorf("%q is %v", text, got)
		}
	}
	// Whatever the place it is cut at, what comes out can be read.
	whole := `{"id":"c1","files":{"b.js":"a \"q\" \\ \u00e4\n"},"edits":[{"x":[1,{"y":"z"}]},{"k":null}],"n":-1.5e3,"t":true}`
	for i := 1; i <= len(whole); i++ {
		if _, ok := Partial(whole[:i]); !ok {
			t.Errorf("cannot read %s", whole[:i])
		}
	}
}
