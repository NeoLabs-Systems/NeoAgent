package credentials

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func usageItems() map[string]Item {
	return map[string]Item{
		"login1": {ID: "login1", Name: "GitHub", Username: "octocat", Password: "pw-secret", HasPassword: true,
			URIs: []string{"https://github.com"}, Fields: []Field{{ID: "f1", Name: "token", Value: "ghp_secret_token", Type: 1}}},
		"empty": {ID: "empty", Name: "Empty"},
	}
}

func TestEnvBindingsReachOnlyTheirComputers(t *testing.T) {
	f := newFixture(t, usageItems())
	ctx := context.Background()
	b := f.broker
	bad := []map[string]any{
		{"alias": "x", "usageType": "env", "connectionId": 1.0, "itemId": "login1"},
		{"alias": "x", "usageType": "env", "connectionId": 1.0, "itemId": "login1", "variables": map[string]any{"PATH": "token"}},
		{"alias": "x", "usageType": "env", "connectionId": 1.0, "itemId": "login1", "variables": map[string]any{"GIT_TOKEN": "token"}},
		{"alias": "x", "usageType": "env", "connectionId": 1.0, "itemId": "login1", "variables": map[string]any{"1BAD": "token"}},
		{"alias": "x", "usageType": "env", "connectionId": 1.0, "itemId": "login1", "variables": map[string]any{"TOKEN": "missing"}},
		{"alias": "x", "usageType": "env", "connectionId": 1.0, "itemId": "login1", "variables": map[string]any{"TOKEN": "token"}, "computers": []any{"mars"}},
	}
	for i, in := range bad {
		if _, err := b.CreateBinding(ctx, 1, "", in); err == nil {
			t.Fatalf("bad env binding %d was accepted", i)
		}
	}
	bd, err := b.CreateBinding(ctx, 1, "", map[string]any{"alias": "gh-cli", "usageType": "env", "connectionId": 1.0, "itemId": "login1",
		"variables": map[string]any{"GH_TOKEN": "token", "GH_USER": UsernameRef}, "computers": []any{"cloud", "LOCAL:mac-1"}})
	if err != nil {
		t.Fatal(err)
	}
	target := bd.Target.(envTarget)
	if strings.Join(target.Variables, ",") != "GH_TOKEN,GH_USER" || strings.Join(target.Computers, ",") != "cloud,local:mac-1" {
		t.Fatalf("target = %+v", target)
	}
	summary, _ := b.SummarizeBindings(ctx, 1, "", "")
	if !strings.Contains(summary, "gh-cli (env; GH_TOKEN, GH_USER on cloud, local:mac-1)") || strings.Contains(summary, "ghp_") {
		t.Fatalf("summary = %q", summary)
	}

	env, err := b.CommandEnv(ctx, 1, "", []string{bd.ID}, RunContext{DeviceTarget: "cloud"})
	if err != nil {
		t.Fatal(err)
	}
	if env["GH_TOKEN"] != "ghp_secret_token" || env["GH_USER"] != "octocat" {
		t.Fatalf("env = %v", env)
	}
	if _, err := b.CommandEnv(ctx, 1, "", []string{bd.ID}, RunContext{DeviceTarget: "daytona"}); err == nil {
		t.Fatal("env reached a computer the binding does not name")
	}
	if _, err := b.CommandEnv(ctx, 1, "", []string{bd.ID}, RunContext{}); err == nil {
		t.Fatal("env reached an unresolved computer")
	}
	if _, err := b.CommandEnv(ctx, 2, "", []string{bd.ID}, RunContext{DeviceTarget: "cloud"}); err == nil {
		t.Fatal("another user used the binding")
	}
	if _, err := b.CommandEnv(ctx, 1, "", []string{bd.ID, bd.ID}, RunContext{DeviceTarget: "cloud"}); err == nil {
		t.Fatal("two bindings set the same variable")
	}

	// The run's later results are scrubbed of every spelling of the values.
	encoded := base64.StdEncoding.EncodeToString([]byte("ghp_secret_token"))
	out := b.Redact("", map[string]any{"stdout": "token=ghp_secret_token " + encoded, "list": []any{"by octocat"}})
	m := out.(map[string]any)
	if m["stdout"] != "token=[redacted] [redacted]" || m["list"].([]any)[0] != "by [redacted]" {
		t.Fatalf("redacted = %v", out)
	}
	if got := b.Redact("other-run", "ghp_secret_token"); got != "ghp_secret_token" {
		t.Fatalf("another run was redacted: %v", got)
	}
	var ops []string
	rows, _ := f.db.R.Query(`SELECT operation || ':' || outcome FROM credential_usage_audit ORDER BY rowid`)
	for rows.Next() {
		var op string
		_ = rows.Scan(&op)
		ops = append(ops, op)
	}
	rows.Close()
	if strings.Join(ops, " ") != "command_env:success command_env:failed command_env:failed command_env:success command_env:failed" {
		t.Fatalf("audit = %v", ops)
	}
}

type fakeAndroid struct {
	pkg   string
	typed []string
	fail  bool
}

func (f *fakeAndroid) DeviceForUser(context.Context, int64) (AndroidDevice, error) { return f, nil }
func (f *fakeAndroid) ForegroundPackage(context.Context) (string, error)           { return f.pkg, nil }
func (f *fakeAndroid) TypeSecret(_ context.Context, field AndroidSelector, text string, _, _ bool) error {
	if f.fail {
		return errors.New("adb: input text '" + text + "' failed")
	}
	f.typed = append(f.typed, field.ResourceID+"="+text)
	return nil
}

func TestAndroidBindingTypesOnlyInItsApp(t *testing.T) {
	f := newFixture(t, usageItems())
	ctx := context.Background()
	b := f.broker
	device := &fakeAndroid{pkg: "com.example.other"}
	if _, err := b.CreateBinding(ctx, 1, "", map[string]any{"alias": "x", "usageType": "android", "connectionId": 1.0, "itemId": "login1"}); err == nil {
		t.Fatal("android binding without packages")
	}
	if _, err := b.CreateBinding(ctx, 1, "", map[string]any{"alias": "x", "usageType": "android", "connectionId": 1.0, "itemId": "empty", "packages": []any{"com.github.android"}}); err == nil {
		t.Fatal("android binding for an item without a login")
	}
	bd, err := b.CreateBinding(ctx, 1, "", map[string]any{"alias": "gh-app", "usageType": "android", "connectionId": 1.0, "itemId": "login1", "packages": []any{"com.github.android"}})
	if err != nil {
		t.Fatal(err)
	}
	in := map[string]any{"binding_id": bd.ID, "stage": "password", "resourceId": "pw"}
	if _, err := b.FillAndroid(ctx, 1, "", in, RunContext{}); err == nil || err.Error() != "Android device is unavailable." {
		t.Fatalf("err = %v", err)
	}
	b.SetAndroid(device)
	if _, err := b.FillAndroid(ctx, 1, "", in, RunContext{}); err == nil {
		t.Fatal("typed into another app")
	}
	device.pkg = "com.github.android"
	res, err := b.FillAndroid(ctx, 1, "", in, RunContext{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Package != "com.github.android" || strings.Contains(res.Message, "pw-secret") || device.typed[0] != "pw=pw-secret" {
		t.Fatalf("result = %+v, typed %v", res, device.typed)
	}
	if got := b.Redact("", "field shows pw-secret"); got != "field shows [redacted]" {
		t.Fatalf("redacted = %v", got)
	}
	device.fail = true
	if _, err := b.FillAndroid(ctx, 1, "", map[string]any{"binding_id": bd.ID, "stage": "username"}, RunContext{}); err == nil || strings.Contains(err.Error(), "octocat") {
		t.Fatalf("failed fill error = %v", err)
	}
	if _, err := b.FillAndroid(ctx, 1, "", map[string]any{"binding_id": bd.ID, "stage": "both"}, RunContext{}); err == nil {
		t.Fatal("accepted stage both")
	}
	if _, err := b.CommandEnv(ctx, 1, "", []string{bd.ID}, RunContext{DeviceTarget: "cloud"}); err == nil {
		t.Fatal("an android binding fed a command")
	}
}

func TestBindingsListBySource(t *testing.T) {
	f := newFixture(t, usageItems())
	ctx := context.Background()
	if _, err := f.broker.CreateBinding(ctx, 1, "", map[string]any{"alias": "gh", "usageType": "browser", "connectionId": 1.0, "itemId": "login1"}); err != nil {
		t.Fatal(err)
	}
	if l, _ := f.broker.ListSourceBindings(ctx, 1, "", "bitwarden"); len(l) != 1 {
		t.Fatalf("bitwarden bindings = %v", l)
	}
	if l, _ := f.broker.ListSourceBindings(ctx, 1, "", "onepassword"); len(l) != 0 {
		t.Fatalf("onepassword bindings = %v", l)
	}
	if _, err := f.broker.ListVaultItems(ctx, 1, "", "onepassword"); err == nil {
		t.Fatal("listed an unregistered source")
	}
}
