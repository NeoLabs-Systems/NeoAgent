package script

import "testing"

func TestWhole(t *testing.T) {
	for code, want := range map[string]string{
		"":                                    "",
		"box(1)":                              "",
		"box(1)\nbox(2":                       "box(1)\n",
		"box(1)\n\n// the lid\nbox(2":         "box(1)\n\n// the lid\n",
		"const a = box(1)\n  .move(2)\npart(": "const a = box(1)\n  .move(2)\n",
		"const a = box(1)\n.move(2":           "",
		"part(\n\"a\",\nbox(1),\n)\nx":        "part(\n\"a\",\nbox(1),\n)\n",
		"function f() {\nreturn 1\n}\nf(":     "function f() {\nreturn 1\n}\n",
		"a(\")\\\"\")\nb":                     "a(\")\\\"\")\n",
		"a('(')\n/* {\n*/\nb":                 "a('(')\n/* {\n*/\n",
		"a(1) // it's (\nb":                   "a(1) // it's (\n",
		"a(`x\n${b(`{`)}\n}`)\nc":             "a(`x\n${b(`{`)}\n}`)\n",
		"a(`x\ny":                             "",
		"a()\n/* so":                          "a()\n",
		"a()\nb('x\\":                         "a()\n",
	} {
		if got := whole(code); got != want {
			t.Errorf("of\n%s\nremains\n%s\nwant\n%s", code, got, want)
		}
	}
}
