package messaging

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMessageArrivingDuringFailureReportingIsNotDropped(t *testing.T) {
	q := NewQueues(nil)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	reporting := make(chan struct{})
	finishReport := make(chan struct{})
	defer func() { close(finishReport) }()
	firstDone := make(chan QueueResult, 1)
	submit := func(content string) QueueResult {
		return q.Process(ctx, ProcessRequest{
			UserID: 1, Message: &Message{AgentID: "agent", Platform: "telegram", ChatID: "chat", Sender: "sender", Content: content},
			Execute: func(_ context.Context, msg *Message) Outcome {
				if msg.Content == "first" {
					return Outcome{Err: errors.New("fixture failure")}
				}
				return Outcome{Result: msg.Content}
			},
			OnError: func(context.Context, Outcome, *Message) {
				close(reporting)
				select {
				case <-finishReport:
				case <-ctx.Done():
				}
			},
		})
	}
	go func() { firstDone <- submit("first") }()
	select {
	case <-reporting:
	case <-ctx.Done():
		t.Fatal("failure report did not start")
	}
	queued := submit("next")
	if !queued.Queued {
		t.Fatal("the new message should wait for the previous run to finish reporting")
	}
	// Wake the error reporter without closing the test's deferred channel.
	select {
	case finishReport <- struct{}{}:
	case <-ctx.Done():
		t.Fatal("failure reporter did not continue")
	}
	out, err := queued.Wait(ctx)
	if err != nil || out.Cancelled || out.Result != "next" {
		t.Fatalf("message arriving during report should finish normally: %+v %v", out, err)
	}
	select {
	case first := <-firstDone:
		if first.FailedCount != 1 || first.ProcessedCount != 2 {
			t.Fatalf("unexpected queue totals: %+v", first)
		}
	case <-ctx.Done():
		t.Fatal("queue did not retire")
	}
}
