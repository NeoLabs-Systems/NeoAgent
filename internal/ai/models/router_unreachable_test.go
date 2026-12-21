package models

import (
	"errors"
	"strings"
	"testing"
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
