package library

import (
	"strings"
	"testing"
)

func TestWhatIsInAMessage(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ message, want string }{
		"plain address":   {"Look at https://a.example/x?y=1&z=2.", "link a.example/x https://a.example/x?y=1&z=2"},
		"with a title":    {"See [**The** offer](https://a.example/ \"hint\") today", "link The offer https://a.example/"},
		"address as text": {"[https://www.a.example/b/](https://www.a.example/b/)", "link a.example/b https://www.a.example/b/"},
		"brackets":        {"(https://a.example/Rome_(city)) and [b](https://b.example/x_(y))", "link a.example/Rome_(city) https://a.example/Rome_(city)\nlink b https://b.example/x_(y)"},
		"emphasis":        {"**https://a.example/x** and <https://b.example>", "link a.example/x https://a.example/x\nlink b.example https://b.example"},
		"pictures too":    {"![Plan](https://a.example/plan.png)", "link Plan https://a.example/plan.png"},
		"this computer":   {"Runs on http://localhost:3000 and http://127.0.0.1/ and http://0.0.0.0:80", ""},
		"not in code":     {"```sh\ncurl https://a.example\n```\nDone", ""},
		"code not ended":  {"```\nhttps://a.example", ""},
		"no address":      {"https:// and http://[broken", ""},
		"table": {"### Prices:\n\n| Item | Cost |\n|:--|--:|\n| [Bed](https://a.example) | 5, or 6 |\n| a \\| b | `x` |\nEnd",
			"table Prices Item,Cost\n[Bed](https://a.example),\"5, or 6\"\na | b,x\nlink Bed https://a.example"},
		"table without a name": {"Some text.\n| A | B |\n|---|---|\n| 1 | 2 |", "table A, B A,B\n1,2"},
		"no table":             {"a | b\nc | d\n\n---", ""},
		"chart":                {"**Plan**\n```mermaid\ngraph TD\n A-->B\n```", "chart Plan graph TD\n A-->B"},
		"chart with a title":   {"```mermaid\npie title Money\n \"a\": 1\n```", "chart Money pie title Money\n \"a\": 1"},
		"other code":           {"```go\nx := 1\n```", ""},
	} {
		var got []string
		for _, item := range contents(c.message) {
			got = append(got, item.Type+" "+item.Title+" "+strings.TrimSpace(item.URL+item.Text))
		}
		if strings.Join(got, "\n") != c.want {
			t.Errorf("%s:\n got %q\nwant %q", name, strings.Join(got, "\n"), c.want)
		}
	}
}

func TestFileNames(t *testing.T) {
	t.Parallel()
	for title, want := range map[string]string{"Costs: May/June?": "Costs MayJune", "...": "table", "": "table", strings.Repeat("ä", 80): strings.Repeat("ä", 60)} {
		if got := fileName(title, "table"); got != want {
			t.Errorf("%q: %q", title, got)
		}
	}
}
