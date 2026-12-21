package models

import (
	"errors"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

func TestSelectInitialModelReportsUnreachableProviders(t *testing.T) {
	_, err := SelectInitialModel(InitialRequest{
		Models:               nil,
		UnreachableProviders: []string{"NeoRouter"},
	})
	var unavail *Unavailable
	if !errors.As(err, &unavail) {
		t.Fatalf("expected *Unavailable, got %T (%v)", err, err)
	}
	if unavail.Code() != "AI_MODELS_UNAVAILABLE" {
		t.Fatalf("code = %q", unavail.Code())
	}
	if !strings.Contains(unavail.Error(), "NeoRouter") || !strings.Contains(unavail.Error(), "could not be reached") {
		t.Fatalf("unexpected message: %q", unavail.Error())
	}
	if strings.Contains(unavail.Error(), "API key") {
		t.Fatalf("message should not claim missing API key: %q", unavail.Error())
	}

	_, err = SelectInitialModel(InitialRequest{
		Models:               nil,
		UnreachableProviders: []string{"OpenAI", "NeoRouter", "OpenAI"},
	})
	if err == nil || !strings.Contains(err.Error(), "OpenAI, NeoRouter") {
		t.Fatalf("expected deduplicated provider list, got %v", err)
	}
}

func TestClassifyAndFormatProviderFailuresByCause(t *testing.T) {
	if got := ClassifyProviderError(&llm.Error{Status: 401, Message: "bad key"}); got != FailureInvalidKey {
		t.Fatalf("401 classified as %q, want %q", got, FailureInvalidKey)
	}
	if got := ClassifyProviderError(&llm.Error{Status: 429, Message: "too many requests"}); got != FailureRateLimited {
		t.Fatalf("429 classified as %q, want %q", got, FailureRateLimited)
	}
	if got := ClassifyProviderError(&llm.Error{Status: 502, Message: "bad gateway"}); got != FailureUnreachable {
		t.Fatalf("502 classified as %q, want %q", got, FailureUnreachable)
	}

	if msg := ProviderFailureError([]ProviderFailure{{Provider: "OpenAI", Kind: FailureInvalidKey}}).Error(); !strings.Contains(msg, "rejected") || !strings.Contains(msg, "OpenAI") {
		t.Fatalf("unexpected invalid-key message: %q", msg)
	}
	if msg := ProviderFailureError([]ProviderFailure{{Provider: "Anthropic", Kind: FailureRateLimited}}).Error(); !strings.Contains(msg, "rate-limited") || !strings.Contains(msg, "Anthropic") {
		t.Fatalf("unexpected rate-limit message: %q", msg)
	}
	if msg := ProviderFailureError([]ProviderFailure{
		{Provider: "OpenAI", Kind: FailureInvalidKey},
		{Provider: "NeoRouter", Kind: FailureUnreachable},
	}).Error(); !strings.Contains(msg, "OpenAI (API key invalid or rejected)") || !strings.Contains(msg, "NeoRouter (unreachable)") {
		t.Fatalf("unexpected mixed-cause message: %q", msg)
	}
}
