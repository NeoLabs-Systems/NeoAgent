package bitwarden

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/credentials"
)

func TestToItem(t *testing.T) {
	var raw map[string]any
	_ = json.Unmarshal([]byte(`{"id":"i1","name":"GitHub","login":{"username":"octocat","password":null,
		"uris":[{"uri":"https://github.com/login"},{"uri":null},{"match":1}]},
		"fields":[{"id":"f1","name":"token","value":"tok","type":1},{"name":"flag","value":true,"type":2},null]}`), &raw)
	want := credentials.Item{ID: "i1", Name: "GitHub", Username: "octocat", HasPassword: true,
		URIs:   []string{"https://github.com/login"},
		Fields: []credentials.Field{{ID: "f1", Name: "token", Value: "tok", Type: 1}, {Name: "flag", Value: "true", Type: 2}}}
	if got := toItem(raw); !reflect.DeepEqual(got, want) {
		t.Fatalf("item = %+v\nwant %+v", got, want)
	}
	if got := toItem(map[string]any{"id": "n", "name": "Note"}); got.HasPassword || got.Username != "" {
		t.Fatalf("secure note = %+v", got)
	}
	if got := toItem(map[string]any{"login": map[string]any{"password": "pw"}}).Read(credentials.PasswordRef); got != "pw" {
		t.Fatalf("password = %q", got)
	}
}

func TestCodedErrorsReachTheAudit(t *testing.T) {
	var err error = coded("BITWARDEN_LOCKED", "locked")
	c, ok := err.(interface{ ErrorCode() string })
	if !ok || c.ErrorCode() != "BITWARDEN_LOCKED" {
		t.Fatal("Bitwarden errors do not carry their code to the credential audit")
	}
}
