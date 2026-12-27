package custom

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func zipOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for name, text := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestStarterIsValid(t *testing.T) {
	data, err := StarterArchive()
	if err != nil {
		t.Fatal(err)
	}
	m, err := ReadArchive(data)
	if err != nil {
		t.Fatal(err)
	}
	// What is stored reads back the same.
	again, err := ParseManifest([]byte(m.encode()), []byte(`{"client_secret":"x"}`))
	if err != nil || again.encode() != m.encode() {
		t.Fatalf("round trip: %v\n%s\n%s", err, m.encode(), again.encode())
	}
}

func TestReadArchive(t *testing.T) {
	const ok = `{"manifestVersion":1,"name":"demo","label":"Demo","description":"d","baseUrl":"https://api.example.com","tools":[{"name":"get","description":"d","request":{"path":"/x"}}]}`
	many := map[string]string{"integration.json": ok}
	for i := range 40 {
		many[strings.Repeat("a", i+1)] = ""
	}
	for name, c := range map[string]struct {
		data []byte
		want string
	}{
		"top level":      {zipOf(t, map[string]string{"integration.json": ok, "README.md": "x"}), ""},
		"in one folder":  {zipOf(t, map[string]string{"demo/integration.json": ok, "__MACOSX/integration.json": "junk"}), ""},
		"nested secrets": {zipOf(t, map[string]string{"integration.json": ok, "secrets.json": `{"a":{"b":"c"}}`}), "secrets.json cannot be read"},
		"empty secret":   {zipOf(t, map[string]string{"integration.json": ok, "secrets.json": `{"a":""}`}), "secrets.json: a must have"},
		"not a zip":      {[]byte("hello"), "not a zip"},
		"no manifest":    {zipOf(t, map[string]string{"a.json": ok}), "no integration.json"},
		"too deep":       {zipOf(t, map[string]string{"a/b/integration.json": ok}), "no integration.json"},
		"two manifests":  {zipOf(t, map[string]string{"a/integration.json": ok, "b/integration.json": ok}), "more than one"},
		"zip bomb":       {zipOf(t, map[string]string{"integration.json": strings.Repeat(" ", maxManifest+1)}), "larger than 256 KB"},
		"too many":       {zipOf(t, many), "more than 32 files"},
		"too large":      {make([]byte, MaxArchive+1), "larger than 1 MB"},
	} {
		t.Run(name, func(t *testing.T) { wantError(t, second(ReadArchive(c.data)), c.want) })
	}
}

func second[T any](_ T, err error) error { return err }

func wantError(t *testing.T, err error, want string) {
	t.Helper()
	switch {
	case want == "" && err != nil:
		t.Fatalf("unexpected error: %v", err)
	case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
		t.Fatalf("got error %v, want %q", err, want)
	}
}

// TestManifestRejects changes one place of the valid example at a time.
func TestManifestRejects(t *testing.T) {
	raw, err := starter.ReadFile("starter/integration.json")
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		change func(m map[string]any)
		want   string
	}{
		"format":             {func(m map[string]any) { m["manifestVersion"] = 2 }, "manifestVersion"},
		"unknown member":     {func(m map[string]any) { m["script"] = "rm" }, "unknown field"},
		"name":               {func(m map[string]any) { m["name"] = "my_api" }, "name must be"},
		"http":               {func(m map[string]any) { m["baseUrl"] = "http://api.example.com" }, "https"},
		"templated host":     {func(m map[string]any) { m["baseUrl"] = "https://{{fields.username}}.example.com" }, "baseUrl"},
		"credentials in url": {func(m map[string]any) { m["baseUrl"] = "https://a:b@api.example.com" }, "baseUrl"},
		"host with path":     {func(m map[string]any) { m["allowedHosts"] = []any{"a.example.com/x"} }, "allowedHosts[0]"},
		"foreign host":       {func(m map[string]any) { request(m)["path"] = ""; request(m)["url"] = "https://evil.example/x" }, "allowedHosts"},
		"host from argument": {func(m map[string]any) { request(m)["path"] = ""; request(m)["url"] = "https://{{args.status}}/x" }, "fixed host"},
		"host suffix": {func(m map[string]any) {
			request(m)["path"] = ""
			request(m)["url"] = "https://login.acme.example{{args.status}}/x"
		}, "fixed host"},
		"environment":       {func(m map[string]any) { request(m)["query"] = map[string]any{"a": "{{env.SECRET}}"} }, "not available"},
		"unknown secret":    {func(m map[string]any) { request(m)["query"] = map[string]any{"a": "{{secrets.nope}}"} }, "secrets.json has no"},
		"keep, bad path":    {func(m map[string]any) { m["auth"].(map[string]any)["keep"] = map[string]any{"id": "a..b"} }, "auth.keep.id must be a path"},
		"unknown kept":      {func(m map[string]any) { request(m)["query"] = map[string]any{"a": "{{auth.nope}}"} }, "not available"},
		"secret as account": {func(m map[string]any) { m["account"] = "{{secrets.client_secret}}" }, "not available"},
		"unknown argument":  {func(m map[string]any) { request(m)["path"] = "/{{args.nope}}" }, "not available"},
		"refresh in a tool": {func(m map[string]any) { request(m)["query"] = map[string]any{"a": "{{refreshToken}}"} }, "not available"},
		"open placeholder":  {func(m map[string]any) { request(m)["path"] = "/{{args.status" }, "not closed"},
		"query in path":     {func(m map[string]any) { request(m)["path"] = "/a?b=c" }, "query"},
		"host header":       {func(m map[string]any) { request(m)["headers"] = map[string]any{"HOST": "x"} }, "set by NeoAgent"},
		"body with GET":     {func(m map[string]any) { request(m)["body"] = "x" }, "no body"},
		"method":            {func(m map[string]any) { request(m)["method"] = "CONNECT" }, "method"},
		"secret account":    {func(m map[string]any) { m["account"] = "{{fields.password}}" }, "not available"},
		"reserved parameter": {func(m map[string]any) {
			tool(m)["parameters"].(map[string]any)["properties"].(map[string]any)["connection_id"] = map[string]any{"type": "string"}
		}, "reserved"},
		"token path": {func(m map[string]any) { m["auth"].(map[string]any)["token"] = "" }, "auth.token"},
		"interval":   {func(m map[string]any) { m["triggers"].([]any)[0].(map[string]any)["intervalMinutes"] = 1 }, "intervalMinutes"},
		"object in trigger": {func(m map[string]any) {
			m["triggers"].([]any)[0].(map[string]any)["parameters"].(map[string]any)["properties"].(map[string]any)["status"] = map[string]any{"type": "object"}
		}, "task editor"},
		"nothing": {func(m map[string]any) { m["tools"], m["triggers"] = nil, nil }, "at least one"},
	} {
		t.Run(name, func(t *testing.T) {
			var m map[string]any
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatal(err)
			}
			c.change(m)
			changed, _ := json.Marshal(m)
			wantError(t, second(ParseManifest(changed, []byte(`{"client_secret":"x"}`))), c.want)
		})
	}
}

func tool(m map[string]any) map[string]any { return m["tools"].([]any)[0].(map[string]any) }

func request(m map[string]any) map[string]any { return tool(m)["request"].(map[string]any) }

func TestTemplates(t *testing.T) {
	v := values{args: map[string]any{"id": "a/b?c#d", "up": "..", "n": json.Number("3"), "list": []any{"x"}}, fields: map[string]any{"q": `"},{"`}}
	for template, want := range map[string]string{"/x/{{args.id}}": "/x/a%2Fb%3Fc%23d", "/{{ args.n }}/y": "/3/y"} {
		if got, err := v.address(template); err != nil || got != want {
			t.Errorf("address(%q) = %q, %v", template, got, err)
		}
	}
	for _, template := range []string{"/{{args.up}}/x", "/.{{args.gone}}", "/{{args.gone}}/x"} {
		if got, err := v.address(template); err == nil {
			t.Errorf("address(%q) = %q, want an error", template, got)
		}
	}
	// Values cannot add structure, single placeholders keep their type and
	// missing ones leave no entry.
	raw, _ := json.Marshal(v.body(map[string]any{"n": "{{args.n}}", "l": "{{args.list}}", "q": "{{fields.q}}", "gone": "{{args.gone}}", "text": "n={{args.n}}"}))
	if want := `{"l":["x"],"n":3,"q":"\"},{\"","text":"n=3"}`; string(raw) != want {
		t.Errorf("body = %s, want %s", raw, want)
	}
}

// The example in the documentation has to work as it is printed.
func TestDocumentedExample(t *testing.T) {
	doc, err := os.ReadFile("../../../docs/custom-integrations.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(doc), "```json\n")
	example, _, _ := strings.Cut(rest, "```")
	_, rest, _ = strings.Cut(rest, "```json\n")
	secrets, _, _ := strings.Cut(rest, "```")
	wantError(t, second(ParseManifest([]byte(example), []byte(secrets))), "")
}
