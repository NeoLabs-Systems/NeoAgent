package tasks

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/cloudsec"
	"github.com/NeoLabs-Systems/neoagent/internal/runledger"
	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// A routine's checks are deterministic tests of what a run did. They run
// after the run and before its result is delivered; the first that fails
// turns the attempt into a failure, so the run is retried with the reason,
// and a routine whose retries all fail reports that reason. Every routine has
// the answered check; taskConfig.checks adds the kinds below.

// Check is one kind of check.
type Check struct {
	Type, Label string
	// ConfigHint tells the model how to write the check's settings.
	ConfigHint string
	// Validate checks and normalizes a check's settings.
	Validate func(config *jsv.Object) (*jsv.Object, error)
	// Summarize is the requirement in a few words, as the run is told it.
	Summarize func(config *jsv.Object) string
	// Verify answers "" when the run passes, or why it does not.
	Verify func(ctx context.Context, ev *runEvidence, config *jsv.Object) (string, error)
}

// maxChecks bounds the checks of one routine.
const maxChecks = 8

// runEvidence is what one attempt left to check.
type runEvidence struct {
	// result is the run's final answer, staged is a message it held for the end.
	result, staged string
	// sent is what already reached the user; noResponse means it chose silence.
	sent       []string
	noResponse bool
	runID      string
	web        Web
	ledger     *runledger.Ledger
	tools      []runledger.ToolOutcome
	toolsRead  bool
}

func (r *Runtime) evidence(res RunResult, delivery *Delivery) *runEvidence {
	ev := &runEvidence{
		result: strings.TrimSpace(stringifyResult(res.Result)), sent: delivery.Sent, noResponse: delivery.NoResponse,
		runID: res.RunID, web: r.cfg.Web, ledger: &runledger.Ledger{DB: r.cfg.DB, Log: r.log},
	}
	if delivery.Staged != nil {
		ev.staged = strings.TrimSpace(delivery.Staged.Content)
	}
	if ev.result == "[NO RESPONSE]" {
		ev.noResponse = true
	}
	return ev
}

// answered: the run gave an answer, sent something or chose silence.
func (ev *runEvidence) answered() bool {
	return len(ev.sent) > 0 || ev.noResponse || ev.result != ""
}

// delivered is the text the user gets from this run: what it sent and the
// answer still to be delivered; "" when it stays silent.
func (ev *runEvidence) delivered() string {
	parts := append([]string{}, ev.sent...)
	if !ev.noResponse && len(ev.sent) == 0 {
		if text := cmpText(ev.result, ev.staged); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

func (ev *runEvidence) toolOutcomes(ctx context.Context) ([]runledger.ToolOutcome, error) {
	if !ev.toolsRead {
		if ev.runID == "" {
			return nil, errors.New("The run left no record to check its tool calls against.")
		}
		tools, err := ev.ledger.ToolOutcomes(ctx, ev.runID)
		if err != nil {
			return nil, err
		}
		ev.tools, ev.toolsRead = tools, true
	}
	return ev.tools, nil
}

// errNotAnswered is the answered check's failure.
var errNotAnswered = errors.New("Background task completed without producing a result or an explicit no-response decision.")

// checksError is a refused checks setting; its text already lists what the
// check expects.
type checksError struct{ error }

func (e checksError) Unwrap() error { return e.error }

// IsChecksError reports whether a refused save is about the routine's checks
// rather than its trigger.
func IsChecksError(err error) bool { return errors.As(err, new(checksError)) }

// checkFailed is a check the run did not pass.
type checkFailed struct{ reason string }

func (e checkFailed) Error() string { return "Routine check failed: " + e.reason }

// verifyRun runs the answered check and then the routine's own checks.
func (r *Runtime) verifyRun(ctx context.Context, checks []any, ev *runEvidence) error {
	if !ev.answered() {
		return errNotAnswered
	}
	for _, raw := range checks {
		config, _ := raw.(*jsv.Object)
		kind := checkKind(jsv.Text(config.Val("type")))
		if kind == nil {
			continue
		}
		reason, err := kind.Verify(ctx, ev, config)
		if err != nil {
			reason = err.Error()
		}
		if reason != "" {
			return checkFailed{reason}
		}
	}
	return nil
}

// checksNote tells the run what it is checked against.
func checksNote(checks []any) string {
	var lines []string
	for _, raw := range checks {
		config, _ := raw.(*jsv.Object)
		if kind := checkKind(jsv.Text(config.Val("type"))); kind != nil {
			lines = append(lines, "- "+kind.Summarize(config))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "This routine checks every run before its result is delivered; a run that fails a check is retried:\n" + strings.Join(lines, "\n")
}

// routineChecks are the checks a stored task config holds.
func routineChecks(taskConfig *jsv.Object) []any {
	list, _ := taskConfig.Val("checks").([]any)
	return list
}

// normalizeChecks checks the checks a request sets: a list, or one check.
func normalizeChecks(v any) ([]any, error) {
	var list []any
	switch v := v.(type) {
	case nil:
		return nil, nil
	case []any:
		list = v
	case *jsv.Object:
		list = []any{v}
	default:
		return nil, checksError{errors.New("checks must be a list of { type, ... } objects.")}
	}
	if len(list) > maxChecks {
		return nil, checksError{fmt.Errorf("A routine takes at most %d checks.", maxChecks)}
	}
	out := make([]any, 0, len(list))
	for _, raw := range list {
		config, ok := raw.(*jsv.Object)
		if !ok {
			return nil, checksError{errors.New("Each check must be an object with a type.")}
		}
		kind := checkKind(jsv.Trim(jsv.Text(config.Val("type"))))
		if kind == nil {
			return nil, checksError{fmt.Errorf("Unknown check type %q. Use one of:\n%s", jsv.Text(config.Val("type")), checkHints())}
		}
		normalized, err := kind.Validate(config)
		if err != nil {
			return nil, checksError{fmt.Errorf("%s check: %w Expected %s", kind.Type, err, kind.ConfigHint)}
		}
		out = append(out, jsv.NewObject().Set("type", kind.Type).Assign(normalized))
	}
	return out, nil
}

func checkHints() string {
	lines := make([]string, len(checkKinds))
	for i, k := range checkKinds {
		lines[i] = "- " + k.Type + ": " + k.ConfigHint
	}
	return strings.Join(lines, "\n")
}

func checkKind(typ string) *Check {
	for _, k := range checkKinds {
		if k.Type == typ {
			return k
		}
	}
	return nil
}

// ---- the kinds -------------------------------------------------------------------

var deliversCheck = Check{
	Type: "delivers", Label: "Always delivers",
	ConfigHint: "{} — the run must send a result; choosing silence ([NO RESPONSE]) fails",
	Validate:   func(*jsv.Object) (*jsv.Object, error) { return jsv.NewObject(), nil },
	Summarize:  func(*jsv.Object) string { return "Deliver a result every run; silence fails." },
	Verify: func(_ context.Context, ev *runEvidence, _ *jsv.Object) (string, error) {
		if ev.delivered() == "" {
			return "The run stayed silent, but this routine must deliver a result every time.", nil
		}
		return "", nil
	},
}

var resultTextCheck = Check{
	Type: "result_text", Label: "Result contains",
	ConfigHint: `{ contains?: text (case ignored), pattern?: regular expression, absent?: true to require that it does not appear }; ` +
		`tests what the user is sent and passes a silent run (add "delivers" to forbid silence)`,
	Validate: func(config *jsv.Object) (*jsv.Object, error) {
		contains := trimText(config.Val("contains"), 300)
		pattern := trimText(config.Val("pattern"), 300)
		if contains == "" && pattern == "" {
			return nil, errors.New("Give the text to look for (contains) or a pattern.")
		}
		if pattern != "" {
			if _, err := regexp.Compile(pattern); err != nil {
				return nil, fmt.Errorf("The pattern is not a valid regular expression: %v.", err)
			}
		}
		return jsv.NewObject().Set("contains", contains).Set("pattern", pattern).Set("absent", normalizeBoolean(config.Val("absent"), false)), nil
	},
	Summarize: func(config *jsv.Object) string {
		what := describeText(config)
		if config.Val("absent") == true {
			return "What you send must not contain " + what + "."
		}
		return "What you send must contain " + what + "."
	},
	Verify: func(_ context.Context, ev *runEvidence, config *jsv.Object) (string, error) {
		text := ev.delivered()
		if text == "" {
			return "", nil
		}
		found := true
		if contains := jsv.Text(config.Val("contains")); contains != "" {
			found = strings.Contains(strings.ToLower(text), strings.ToLower(contains))
		}
		if pattern := jsv.Text(config.Val("pattern")); found && pattern != "" {
			re, err := regexp.Compile(pattern)
			if err != nil {
				return "", err
			}
			found = re.MatchString(text)
		}
		absent := config.Val("absent") == true
		switch {
		case absent && found:
			return "The result contains " + describeText(config) + ", which it must not.", nil
		case !absent && !found:
			return "The result does not contain " + describeText(config) + ".", nil
		}
		return "", nil
	},
}

func describeText(config *jsv.Object) string {
	var parts []string
	if contains := jsv.Text(config.Val("contains")); contains != "" {
		parts = append(parts, fmt.Sprintf("%q", contains))
	}
	if pattern := jsv.Text(config.Val("pattern")); pattern != "" {
		parts = append(parts, "a match for /"+pattern+"/")
	}
	return strings.Join(parts, " and ")
}

var toolNamePattern = regexp.MustCompile(`^[A-Za-z0-9_.:\-]{1,120}$`)

var toolSucceededCheck = Check{
	Type: "tool_succeeded", Label: "Tool succeeded",
	ConfigHint: `{ tool: tool name, e.g. "google_workspace_calendar_create_event", minCount?: 1-50 (default 1) }; the run must call the tool successfully, whatever it answers`,
	Validate: func(config *jsv.Object) (*jsv.Object, error) {
		tool, err := requiredText(pick(config, "tool", "toolName", "tool_name"), 120, "Name the tool the run must call.")
		if err != nil {
			return nil, err
		}
		if !toolNamePattern.MatchString(tool) {
			return nil, errors.New("A tool name has only letters, digits and _ . : -.")
		}
		return jsv.NewObject().Set("tool", tool).Set("minCount", float64(boundedInteger(pick(config, "minCount", "min_count"), 1, 1, 50))), nil
	},
	Summarize: func(config *jsv.Object) string {
		if n := jsv.Number(config.Val("minCount")); n > 1 {
			return fmt.Sprintf("Call %s successfully at least %s times.", jsv.Text(config.Val("tool")), jsv.String(n))
		}
		return "Call " + jsv.Text(config.Val("tool")) + " successfully."
	},
	Verify: func(ctx context.Context, ev *runEvidence, config *jsv.Object) (string, error) {
		tools, err := ev.toolOutcomes(ctx)
		if err != nil {
			return "", err
		}
		name, want := jsv.Text(config.Val("tool")), max(1, int(jsv.Number(config.Val("minCount"))))
		got := 0
		for _, t := range tools {
			if t.Name == name && t.Status == "success" {
				got++
			}
		}
		if got < want {
			return fmt.Sprintf("The run called %s successfully %d time(s); this routine needs %d.", name, got, want), nil
		}
		return "", nil
	},
}

var urlCheck = Check{
	Type: "url_ok", Label: "Address answers",
	ConfigHint: `{ url: public http(s) address, status?: exact HTTP status (default any 2xx), contains?: text the answer must hold }; read after the run`,
	Validate: func(config *jsv.Object) (*jsv.Object, error) {
		address, err := requiredText(pick(config, "url", "address"), 2000, "Give the address to check.")
		if err != nil {
			return nil, err
		}
		if check := cloudsec.DefaultChecker().Check(address); !check.Allowed {
			return nil, errors.New(check.Reason)
		}
		status, err := optionalNumber(config.Val("status"))
		if err != nil {
			return nil, err
		}
		if n, ok := status.(float64); ok && (!jsv.IsInteger(n) || n < 100 || n > 599) {
			return nil, errors.New("The status must be an HTTP status code such as 200.")
		}
		return jsv.NewObject().Set("url", address).Set("status", status).Set("contains", trimText(config.Val("contains"), 300)), nil
	},
	Summarize: func(config *jsv.Object) string {
		out := jsv.Text(config.Val("url")) + " must answer " + expectedStatus(config)
		if contains := jsv.Text(config.Val("contains")); contains != "" {
			out += fmt.Sprintf(" containing %q", contains)
		}
		return out + " after the run."
	},
	Verify: func(ctx context.Context, ev *runEvidence, config *jsv.Object) (string, error) {
		if ev.web == nil {
			return "Web checks are not available on this server.", nil
		}
		address := jsv.Text(config.Val("url"))
		resp, err := ev.web.Fetch(ctx, address)
		if err != nil {
			return address + " could not be read: " + err.Error(), nil
		}
		want, ok := config.Val("status").(float64)
		if (ok && resp.Status != int(want)) || (!ok && (resp.Status < 200 || resp.Status > 299)) {
			return fmt.Sprintf("%s answered HTTP %d, expected %s.", address, resp.Status, expectedStatus(config)), nil
		}
		if contains := jsv.Text(config.Val("contains")); contains != "" && !strings.Contains(strings.ToLower(resp.Body), strings.ToLower(contains)) {
			return fmt.Sprintf("%s does not contain %q.", address, contains), nil
		}
		return "", nil
	},
}

func expectedStatus(config *jsv.Object) string {
	if n, ok := config.Val("status").(float64); ok {
		return "HTTP " + jsv.String(n)
	}
	return "HTTP 2xx"
}

// checkKinds is every check a routine can add, in the order the app lists them.
var checkKinds = []*Check{&deliversCheck, &resultTextCheck, &toolSucceededCheck, &urlCheck}
