package telemetry

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent"
	aimodels "github.com/NeoLabs-Systems/neoagent/internal/ai/models"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging/httpplatforms"
	"github.com/NeoLabs-Systems/neoagent/internal/schema"
	"github.com/NeoLabs-Systems/neoagent/internal/settings"
	"github.com/NeoLabs-Systems/neoagent/internal/voice"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
	sdk "github.com/NeoLabs-Systems/neolabs-go/telemetry"
	"github.com/NeoLabs-Systems/neolabs-go/telemetry/manifest"
)

func parsed(t *testing.T) *manifest.Manifest {
	t.Helper()
	m, err := manifest.Parse(neoagent.NeoAnalyticsManifest)
	if err != nil {
		t.Fatalf("neoanalytics.yaml: %v", err)
	}
	return m
}

func TestManifestParses(t *testing.T) {
	m := parsed(t)
	if m.App != "neoagent" || m.Name != "NeoAgent" {
		t.Fatalf("app %q name %q", m.App, m.Name)
	}
	for _, name := range []string{EventAgentRuns, EventRunDuration, EventRunErrors, EventToolCalls, EventModelCalls,
		EventVoiceSessions, EventMessagingRuns, EventSetup, EventMessaging, EventOnboarding} {
		if _, ok := m.Events[name]; !ok {
			t.Errorf("event %s is not declared", name)
		}
	}
	if len(m.Features) == 0 || len(m.Sections) == 0 {
		t.Fatal("features and sections are required")
	}
}

func allows(t *testing.T, m *manifest.Manifest, event, prop, value string) {
	t.Helper()
	if !m.Events[event].Props[prop].Allows(value) {
		t.Errorf("%s.%s does not allow %q", event, prop, value)
	}
}

// The closed lists in neoanalytics.yaml must cover NeoAgent's own registries, so a
// new built-in tool group, provider or platform is not silently counted as
// custom or other.
func TestManifestCoversBuiltInLists(t *testing.T) {
	m := parsed(t)
	registry, err := tools.NewRegistry(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range registry.StaticNames() {
		group := registry.Meta(name, nil).Group
		if ToolGroup(group) != group {
			t.Errorf("tool group %q of %s is missing from toolGroups", group, name)
		}
		allows(t, m, EventToolCalls, "group", group)
	}
	allows(t, m, EventToolCalls, "group", ToolGroup("external"))
	for _, id := range settings.BuiltInProviderIDs() {
		if ModelProvider(id) != id {
			t.Errorf("provider %q is missing from modelProviders", id)
		}
		allows(t, m, EventModelCalls, "provider", id)
	}
	for _, p := range voice.LiveProviders() {
		allows(t, m, EventVoiceSessions, "provider", p.ID)
	}
	platforms := []string{"telegram", "discord", "slack", "github", "whatsapp"}
	for name := range httpplatforms.Factories(httpplatforms.Deps{}) {
		platforms = append(platforms, name)
	}
	for _, p := range platforms {
		if MessagingPlatform(p) != p {
			t.Errorf("platform %q is missing from messagingPlatforms", p)
		}
		allows(t, m, EventMessagingRuns, "platform", p)
	}
}

func newTestTelemetry(t *testing.T, enabled string) *Telemetry {
	t.Helper()
	sink := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusAccepted) }))
	t.Cleanup(sink.Close)
	tel, err := New(Config{
		DataDir: t.TempDir(), Version: "1.2.3", Endpoint: sink.URL,
		Getenv: func(k string) string {
			if k == "ANALYTICS_ENABLED" {
				return enabled
			}
			return ""
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return tel
}

// Every value the typed methods produce must pass the manifest, whatever
// NeoAgent hands them.
func TestReportedValuesPassTheManifest(t *testing.T) {
	tel := newTestTelemetry(t, "")
	if !tel.Enabled() {
		t.Fatal("reporting must be on by default")
	}
	types := []string{"user", "task", "subagent", "agent_delegation", "agent_task", "schedule", "webhook", "email", "", "messaging_member_joined"}
	sources := []string{"web", "messaging", "voice_live", "tasks", "schedule", "manual", "webhook", "cli", "agent", "agent_delegation", "", "email"}
	statuses := []string{"completed", "failed", "stopped", "interrupted", "cancelled", "paused", ""}
	errs := []error{nil, &aimodels.RateLimitExceeded{}, &aimodels.Unavailable{Message: "x"}, context.DeadlineExceeded,
		&llm.Error{Code: "MODEL_CALL_TIMEOUT"}, &llm.Error{Status: 500}, errors.New("boom")}
	for _, ty := range types {
		for _, src := range sources {
			for _, st := range statuses {
				for _, err := range errs {
					tel.RunEnded(ty, src, "telegram", st, "delivery_failed", err, 3*time.Minute)
				}
			}
		}
	}
	tel.RunEnded("user", "messaging", "my-own-bridge", "completed", "", nil, time.Hour)
	for _, d := range []time.Duration{0, 15 * time.Second, time.Minute, 5 * time.Minute, 20 * time.Minute, 2 * time.Hour} {
		tel.RunEnded("user", "web", "", "completed", "", nil, d)
	}
	for _, g := range []string{"files", "shell", "mcp", "integration", "external", "", "something-new"} {
		tel.ToolCalled(g, false, false)
		tel.ToolCalled(g, true, false)
		tel.ToolCalled(g, true, true)
	}
	for _, p := range append(settings.BuiltInProviderIDs(), "my-proxy", "") {
		for _, class := range []string{"", "timeout", "rate_limited", "provider_unavailable", "auth", "bad_request", "unknown", "weird_code"} {
			tel.ModelCalled(p, class)
		}
	}
	for _, platform := range []string{"voice_live", "wearable_live", "other"} {
		for _, p := range []string{"openai", "google", "neorouter_openai", "neorouter_google", "speech", "elsewhere"} {
			tel.VoiceSessionOpened(platform, p, true, nil)
			tel.VoiceSessionOpened(platform, p, false, errors.New("x"))
		}
	}
	for _, step := range []string{StepAdminCreated, StepModelWorking, StepFirstRun, StepFirstSchedule, StepFirstMessaging, StepFirstVoice} {
		tel.Step(step)
	}
	if dropped := tel.Client().Status().Dropped; len(dropped) > 0 {
		t.Fatalf("dropped by the manifest: %v", dropped)
	}
}

func TestDisabledReporterIsSilent(t *testing.T) {
	tel := newTestTelemetry(t, "false")
	if tel.Enabled() {
		t.Fatal("ANALYTICS_ENABLED=false must disable reporting")
	}
	tel.RunEnded("user", "web", "", "completed", "", nil, time.Second)
	if s := tel.Client().Status(); s.Enabled || s.InstallID != "" {
		t.Fatalf("%+v", s)
	}
	var none *Telemetry
	none.RunEnded("user", "web", "", "completed", "", nil, time.Second)
	none.ToolCalled("files", false, false)
	none.ModelCalled("openai", "")
	none.VoiceSessionOpened("voice_live", "openai", false, nil)
	none.Step(StepFirstRun)
	none.RegisterSnapshots(nil)
	if none.Enabled() || none.InjectScript("<head></head>") != "<head></head>" {
		t.Fatal("a nil reporter does nothing")
	}
}

func TestRunMapping(t *testing.T) {
	cases := []struct{ ty, src, want string }{
		{"user", "web", "chat"},
		{"user", "messaging", "messaging"},
		{"user", "voice_live", "voice"},
		{"schedule", "schedule", "schedule"},
		{"schedule", "manual", "manual"},
		{"webhook", "webhook", "webhook"},
		{"email", "email", "event"},
		{"subagent", "web", "subagent"},
		{"agent_delegation", "agent_delegation", "agent"},
		{"user", "cli", "cli"},
	}
	for _, c := range cases {
		if got := RunTrigger(c.ty, c.src); got != c.want {
			t.Errorf("RunTrigger(%q, %q) = %q, want %q", c.ty, c.src, got, c.want)
		}
	}
	if got := RunErrorClass("", fmt.Errorf("wrapped: %w", &aimodels.Unavailable{})); got != "no_model" {
		t.Errorf("no model: %s", got)
	}
	if got := RunErrorClass("delivery_ambiguous", nil); got != "delivery_failed" {
		t.Errorf("delivery: %s", got)
	}
	if Channel("dev", "stable") != "dev" || Channel("3.9.1-beta.17", "stable") != "beta" || Channel("3.9.1", "stable") != "stable" {
		t.Error("Channel")
	}
}

// The snapshots read the real schema and only send declared values.
func TestSnapshotsOnRealSchema(t *testing.T) {
	ctx := context.Background()
	db, err := dbx.Open(ctx, filepath.Join(t.TempDir(), "neoagent.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := schema.Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	m := parsed(t)
	check := func(event string, props sdk.Props, ok bool) {
		t.Helper()
		if !ok {
			t.Fatalf("%s: no snapshot", event)
		}
		if err := m.Check(manifest.KindSnapshot, event, props, false); err != nil {
			t.Fatalf("%s %v: %v", event, props, err)
		}
	}
	props, ok := setupSnapshot(ctx, db.R)
	check(EventSetup, props, ok)
	if props["users"] != "0" || props["memories"] != "0" {
		t.Fatalf("empty install: %v", props)
	}
	if steps := reachedSteps(ctx, db.R); len(steps) != 0 {
		t.Fatalf("empty install reached %v", steps)
	}

	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.W.ExecContext(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(`INSERT INTO users (id, username, password, is_admin) VALUES (1, 'admin', 'x', 1)`)
	mustExec(`INSERT INTO platform_connections (user_id, platform, status) VALUES (1, 'telegram', 'connected'), (1, 'matrix', 'connected'), (1, 'slack', 'disconnected')`)
	mustExec(`INSERT INTO scheduled_tasks (user_id, name) VALUES (1, 'Morning')`)

	props, ok = setupSnapshot(ctx, db.R)
	check(EventSetup, props, ok)
	if props["users"] != "1-2" || props["scheduled_tasks"] != "1-2" {
		t.Fatalf("setup: %v", props)
	}
	props, ok = messagingSnapshot(ctx, db.R)
	check(EventMessaging, props, ok)
	if props["platforms"] != "2-5" || props["telegram"] != "true" || props["slack"] != "false" || props["other"] != "true" {
		t.Fatalf("messaging: %v", props)
	}
	got := map[string]bool{}
	for _, s := range reachedSteps(ctx, db.R) {
		got[s] = true
	}
	if !got[StepAdminCreated] || !got[StepFirstSchedule] || !got[StepFirstMessaging] || got[StepFirstRun] {
		t.Fatalf("steps: %v", got)
	}
}
