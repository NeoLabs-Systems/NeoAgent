// Package telemetry wires NeoAgent to NeoAnalytics through the shared NeoLabs
// telemetry client. It holds the app's event vocabulary (see neoanalytics.yaml in
// the repository root) as typed methods that map NeoAgent's own values onto
// the closed lists the manifest declares, so call sites cannot send a value
// the manifest does not allow.
//
// A nil *Telemetry is valid and does nothing, so services work without it in
// tests and in the CLI commands that do not serve.
package telemetry

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent"
	aimodels "github.com/NeoLabs-Systems/neoagent/internal/ai/models"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
	sdk "github.com/NeoLabs-Systems/neolabs-go/telemetry"
)

// Key is NeoAgent's public NeoAnalytics write key.
const Key = "nd_pub_466cf887f53bc51180061316ea2702c1"

// Event names declared in neoanalytics.yaml.
const (
	EventAgentRuns     = "agent_runs"
	EventRunDuration   = "run_duration"
	EventRunErrors     = "run_errors"
	EventToolCalls     = "tool_calls"
	EventModelCalls    = "model_calls"
	EventVoiceSessions = "voice_sessions"
	EventMessagingRuns = "messaging_runs"
	EventSetup         = "setup"
	EventMessaging     = "messaging"
	EventOnboarding    = "onboarding"
)

// Onboarding steps.
const (
	StepAdminCreated   = "admin_created"
	StepModelWorking   = "model_working"
	StepFirstRun       = "first_run"
	StepFirstSchedule  = "first_schedule"
	StepFirstMessaging = "first_messaging"
	StepFirstVoice     = "first_voice"
)

// Telemetry is NeoAgent's NeoAnalytics reporter.
type Telemetry struct {
	c *sdk.Client
}

// Config configures New.
type Config struct {
	// DataDir keeps telemetry.json (the installation id).
	DataDir string
	// Version is the running release (buildinfo.Version).
	Version string
	// Channel is the release channel; empty derives it from Version and
	// NEOAGENT_RELEASE_CHANNEL.
	Channel string
	// Getenv reads ANALYTICS_ENABLED and NEOANALYTICS_ENDPOINT; nil means os.Getenv.
	Getenv    func(string) string
	Logger    *slog.Logger
	StartedAt time.Time
	// Endpoint overrides the NeoAnalytics endpoint (tests).
	Endpoint string
}

// New creates the reporter. A manifest error is returned so tests catch it;
// the reporter is still usable (and silent) in that case.
func New(cfg Config) (*Telemetry, error) {
	c, err := sdk.New(sdk.Config{
		Manifest:  neoagent.NeoAnalyticsManifest,
		Version:   cfg.Version,
		Channel:   cfg.Channel,
		Key:       Key,
		Endpoint:  cfg.Endpoint,
		DataDir:   cfg.DataDir,
		Getenv:    cfg.Getenv,
		Logger:    cfg.Logger,
		StartedAt: cfg.StartedAt,
	})
	return &Telemetry{c: c}, err
}

// Channel is the release channel a build reports: "dev" for development
// builds, "beta" for beta releases, otherwise the configured channel.
func Channel(version, configured string) string {
	switch {
	case version == "" || version == "dev":
		return "dev"
	case strings.Contains(version, "-beta"):
		return "beta"
	case configured != "":
		return configured
	}
	return "stable"
}

// Enabled reports whether anything is sent.
func (t *Telemetry) Enabled() bool { return t != nil && t.c.Enabled() }

// Client is the shared telemetry client (nil for a nil reporter).
func (t *Telemetry) Client() *sdk.Client {
	if t == nil {
		return nil
	}
	return t.c
}

// Start begins reporting until ctx ends.
func (t *Telemetry) Start(ctx context.Context) {
	if t != nil {
		t.c.Start(ctx)
	}
}

// Handler serves the browser script and the relay for the app's own clients.
func (t *Telemetry) Handler() http.Handler { return t.Client().Handler() }

// InjectScript adds the browser script to a page while reporting is on.
func (t *Telemetry) InjectScript(page string) string { return t.Client().InjectScript(page) }

// APIUsage counts API requests under prefix by feature group.
func (t *Telemetry) APIUsage(prefix string) func(http.Handler) http.Handler {
	return t.Client().APIUsage(prefix)
}

// StatusHandler answers GET with what is reported and POST with a reset of
// the installation id. Mount it behind the admin check.
func (t *Telemetry) StatusHandler() http.Handler { return t.Client().StatusHandler() }

// Step records an onboarding step (once per installation).
func (t *Telemetry) Step(step string) {
	if t.Enabled() {
		t.c.Step(EventOnboarding, step)
	}
}

// ---- agent runs -------------------------------------------------------------

// RunEnded reports one finished agent run. triggerType and triggerSource are
// the run's own fields, platform the messaging platform of a messaging run,
// status the run's final status and err the error the run returned.
func (t *Telemetry) RunEnded(triggerType, triggerSource, platform, status, deliveryStatus string, err error, took time.Duration) {
	if !t.Enabled() {
		return
	}
	trigger := RunTrigger(triggerType, triggerSource)
	outcome := RunOutcome(status, err)
	t.c.Count(EventAgentRuns, sdk.Props{"trigger": trigger, "outcome": outcome}, 1)
	t.c.Count(EventRunDuration, sdk.Props{"duration": RunDurationBand(took), "trigger": trigger}, 1)
	if outcome == "failed" {
		t.c.Error(EventRunErrors, RunErrorClass(deliveryStatus, err))
	}
	if trigger == "messaging" {
		t.c.Count(EventMessagingRuns, sdk.Props{"platform": MessagingPlatform(platform)}, 1)
	}
	if outcome == "completed" {
		t.c.Step(EventOnboarding, StepFirstRun)
		switch trigger {
		case "schedule":
			t.c.Step(EventOnboarding, StepFirstSchedule)
		case "messaging":
			t.c.Step(EventOnboarding, StepFirstMessaging)
		}
	}
}

// RunTrigger maps a run's trigger type and source onto the manifest's list.
func RunTrigger(triggerType, triggerSource string) string {
	if triggerSource == "manual" {
		return "manual"
	}
	switch triggerType {
	case "subagent":
		return "subagent"
	case "agent_delegation", "agent_task":
		return "agent"
	case "webhook":
		return "webhook"
	}
	switch triggerSource {
	case "web", "":
		if triggerType == "user" || triggerType == "" {
			return "chat"
		}
	case "messaging":
		return "messaging"
	case "voice_live", "wearable_live":
		return "voice"
	case "schedule", "tasks":
		return "schedule"
	case "manual":
		return "manual"
	case "webhook":
		return "webhook"
	case "cli":
		return "cli"
	case "agent", "agent_delegation":
		return "agent"
	}
	switch triggerType {
	case "schedule":
		return "schedule"
	case "user":
		return "chat"
	case "", "messaging_member_joined":
		return "other"
	}
	// Other scheduled-task triggers react to an event (mail, MCP status, ...).
	return "event"
}

// RunOutcome maps a run's final status onto the manifest's list.
func RunOutcome(status string, err error) string {
	if err != nil {
		return "failed"
	}
	switch status {
	case "completed", "failed", "stopped", "interrupted":
		return status
	case "cancelled":
		return "stopped"
	}
	return "other"
}

// RunErrorClass is the class of a failed run.
func RunErrorClass(deliveryStatus string, err error) string {
	if err == nil {
		if strings.HasPrefix(deliveryStatus, "delivery_") {
			return "delivery_failed"
		}
		return "other"
	}
	var limited *aimodels.RateLimitExceeded
	if errors.As(err, &limited) {
		return "usage_limit"
	}
	var unavailable *aimodels.Unavailable
	if errors.As(err, &unavailable) {
		return "no_model"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	if e := llm.AsError(err); e != nil {
		if e.Code == "MODEL_CALL_TIMEOUT" {
			return "timeout"
		}
		return "model_error"
	}
	return "other"
}

// RunDurationBand is the band of a run's duration. Agent runs last from
// seconds to hours, so the bands reach further than sdk.DurationBand.
func RunDurationBand(d time.Duration) string {
	switch {
	case d < 10*time.Second:
		return "<10s"
	case d < 30*time.Second:
		return "10-30s"
	case d < 2*time.Minute:
		return "30s-2m"
	case d < 10*time.Minute:
		return "2-10m"
	case d < 30*time.Minute:
		return "10-30m"
	}
	return "30m+"
}

// messagingPlatforms are the built-in chat platforms (wiring.messagingFactories).
var messagingPlatforms = map[string]bool{
	"telegram": true, "whatsapp": true, "discord": true, "slack": true, "signal": true, "matrix": true,
	"teams": true, "google_chat": true, "mattermost": true, "line": true, "github": true, "feishu": true,
	"nextcloud_talk": true, "nostr": true, "synology_chat": true, "tlon": true, "wechat": true,
	"webchat": true, "zalo": true, "zalo_personal": true, "imessage": true, "bluebubbles": true, "irc": true,
	"twitch": true, "email": true,
}

// MessagingPlatform keeps a built-in platform and maps anything else to other.
func MessagingPlatform(platform string) string {
	platform = strings.ToLower(strings.TrimSpace(platform))
	if messagingPlatforms[platform] {
		return platform
	}
	return "other"
}

// ---- tools and models -------------------------------------------------------

// toolGroups are the groups of the built-in tool registry
// (internal/ai/tools/definitions.json).
var toolGroups = map[string]bool{
	"agents": true, "android": true, "browser": true, "canvas": true, "config": true, "control": true, "data": true,
	"desktop": true, "files": true, "media": true, "memory": true, "messaging": true, "mcp": true,
	"shell": true, "skills": true, "tasks": true, "web": true, "integration": true,
}

// ToolGroup maps a tool's registry group onto the manifest's list: tools the
// registry does not know ("external": skills and custom tools) are custom.
func ToolGroup(group string) string {
	if toolGroups[group] {
		return group
	}
	return "custom"
}

// ToolCalled reports one finished tool call.
func (t *Telemetry) ToolCalled(group string, failed, blocked bool) {
	if !t.Enabled() {
		return
	}
	outcome := "ok"
	switch {
	case blocked:
		outcome = "blocked"
	case failed:
		outcome = "error"
	}
	t.c.Count(EventToolCalls, sdk.Props{"group": ToolGroup(group), "outcome": outcome}, 1)
}

// modelProviders are the built-in AI providers (settings.BuiltInProviderIDs).
var modelProviders = map[string]bool{
	"openai": true, "openai-compatible": true, "anthropic": true, "google": true, "grok": true,
	"grok-oauth": true, "nvidia": true, "minimax": true, "github-copilot": true, "openai-codex": true,
	"claude-code": true, "nous": true, "openrouter": true, "typesafe": true, "neorouter": true, "ollama": true,
}

// ModelProvider keeps a built-in provider id and maps anything else to custom.
func ModelProvider(provider string) string {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if modelProviders[provider] {
		return provider
	}
	return "custom"
}

// ModelCalled reports one model call. errorClass is "" for a successful call,
// otherwise the class the engine records in its run ledger.
func (t *Telemetry) ModelCalled(provider, errorClass string) {
	if !t.Enabled() {
		return
	}
	outcome := "ok"
	switch errorClass {
	case "":
	case "timeout", "rate_limited", "provider_unavailable", "auth", "bad_request":
		outcome = errorClass
	default:
		outcome = "other"
	}
	t.c.Count(EventModelCalls, sdk.Props{"provider": ModelProvider(provider), "outcome": outcome}, 1)
	if outcome == "ok" {
		t.c.Step(EventOnboarding, StepModelWorking)
	}
}

// ---- voice ------------------------------------------------------------------

// VoiceSessionOpened reports a new live voice call (not a reattach).
func (t *Telemetry) VoiceSessionOpened(platform, provider string, agentInitiated bool, err error) {
	if !t.Enabled() {
		return
	}
	surface := "other"
	switch platform {
	case "voice_live":
		surface = "app"
	case "wearable_live":
		surface = "wearable"
	}
	switch provider {
	case "openai", "google", "neorouter_openai", "neorouter_google", "speech":
	default:
		provider = "other"
	}
	initiated := "person"
	if agentInitiated {
		initiated = "agent"
	}
	outcome := "connected"
	if err != nil {
		outcome = "failed"
	}
	t.c.Count(EventVoiceSessions, sdk.Props{"surface": surface, "provider": provider, "initiated": initiated, "outcome": outcome}, 1)
	if err == nil {
		t.c.Step(EventOnboarding, StepFirstVoice)
	}
}
