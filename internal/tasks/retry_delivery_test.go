package tasks

import (
	"context"
	"errors"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

type engineFunc func(RunRequest) (RunResult, error)

func (f engineFunc) RunTask(_ context.Context, req RunRequest) (RunResult, error) { return f(req) }

// recordingMessaging keeps what the tasks send.
type recordingMessaging struct {
	Messaging
	sent []SendRequest
	// refuses is why no attachment can go out.
	refuses error
}

func (m *recordingMessaging) CheckAttachment(context.Context, int64, string, Target, string) error {
	return m.refuses
}

func (*recordingMessaging) IsRefusedSharedRecipient(int64, string, Target) bool { return false }
func (*recordingMessaging) ReachableSharedTarget(_ int64, _ string, t Target) Target {
	return t
}
func (*recordingMessaging) IsPublicPlatform(string) bool                   { return false }
func (*recordingMessaging) PlatformConnected(int64, string, string) bool   { return true }
func (*recordingMessaging) FormatOutgoing(_ string, content string) string { return content }
func (m *recordingMessaging) Send(_ context.Context, req SendRequest) (any, error) {
	m.sent = append(m.sent, req)
	return nil, nil
}

func TestRetriedTaskDoesNotSendTheFailedAttemptsAttachment(t *testing.T) {
	attempts := 0
	rt, _, _ := newTestRuntime(t, engineFunc(func(req RunRequest) (RunResult, error) {
		attempts++
		if attempts == 1 {
			req.Delivery.Staged = &StagedMessage{Platform: "telegram", Content: "Draft report", MediaPath: "/artifacts/draft.pdf"}
			return RunResult{RunID: "run-1"}, errors.New("The model stopped answering.")
		}
		return RunResult{RunID: "run-2", Result: jsv.NewObject().Set("content", "Final report")}, nil
	}))
	messaging := &recordingMessaging{}
	rt.cfg.Messaging = messaging
	ctx := context.Background()
	created, err := rt.CreateTask(ctx, 1, "main", jsv.NewObject().
		Set("name", "Report").
		Set("triggerType", "schedule").
		Set("triggerConfig", jsv.NewObject().Set("cronExpression", "0 9 * * *")).
		Set("taskType", "agent_prompt").
		Set("taskConfig", jsv.NewObject().Set("prompt", "Write the report").Set("notifyPlatform", "telegram").Set("notifyTo", "42")).
		Set("enabled", true))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt.RunTaskNow(ctx, int64(jsv.Number(created.Val("id"))), 1); err != nil {
		t.Fatal(err)
	}
	rt.Wait()

	if attempts != 2 || len(messaging.sent) != 1 {
		t.Fatalf("attempts = %d, sent = %+v", attempts, messaging.sent)
	}
	if got := messaging.sent[0]; got.Message != "Final report" || got.MediaPath != "" {
		t.Fatalf("sent %q with attachment %q, want only the second attempt's answer", got.Message, got.MediaPath)
	}
}

func TestResultGoesOutWhenItsAttachmentCannot(t *testing.T) {
	rt, _, _ := newTestRuntime(t, engineFunc(func(req RunRequest) (RunResult, error) {
		req.Delivery.Staged = &StagedMessage{Platform: "telegram", Content: "Draft", MediaPath: "chart.png"}
		return RunResult{RunID: "run-1", Result: jsv.NewObject().Set("content", "Final report")}, nil
	}))
	messaging := &recordingMessaging{refuses: errors.New("Message attachment does not exist.")}
	rt.cfg.Messaging = messaging
	ctx := context.Background()
	created, err := rt.CreateTask(ctx, 1, "main", jsv.NewObject().
		Set("name", "Report").
		Set("triggerType", "schedule").
		Set("triggerConfig", jsv.NewObject().Set("cronExpression", "0 9 * * *")).
		Set("taskType", "agent_prompt").
		Set("taskConfig", jsv.NewObject().Set("prompt", "Write the report").Set("notifyPlatform", "telegram").Set("notifyTo", "42")).
		Set("enabled", true))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt.RunTaskNow(ctx, int64(jsv.Number(created.Val("id"))), 1); err != nil {
		t.Fatal(err)
	}
	rt.Wait()

	if len(messaging.sent) != 1 || messaging.sent[0].Message != "Final report" || messaging.sent[0].MediaPath != "" {
		t.Fatalf("sent %+v", messaging.sent)
	}
}
