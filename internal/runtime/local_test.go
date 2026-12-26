package runtime

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestLocalBrowserUnsupportedMethodsGuideToSupportedPaths(t *testing.T) {
	b := &localBrowser{backend: &LocalBackend{}, key: "1"}
	ctx := context.Background()

	cases := []struct {
		name      string
		call      func() (*Object, error)
		wantCode  string
		wantParts []string
		forbid    []string
	}{
		{
			name:     "extract",
			call:     func() (*Object, error) { return b.Extract(ctx, nil, nil, false) },
			wantCode: "LOCAL_BROWSER_DOM_UNAVAILABLE",
			wantParts: []string{
				"not supported in the local desktop browser",
				"web_extract",
				"browser_screenshot",
				"desktop_observe",
				`device="cloud"`,
				"Do not use AppleScript/osascript",
			},
			forbid: []string{"or the shell"},
		},
		{
			name:     "extract_content",
			call:     func() (*Object, error) { return b.ExtractContent(ctx, nil) },
			wantCode: "LOCAL_BROWSER_DOM_UNAVAILABLE",
			wantParts: []string{
				"not supported in the local desktop browser",
				"web_extract",
			},
			forbid: []string{"or the shell"},
		},
		{
			name:     "evaluate",
			call:     func() (*Object, error) { return b.Evaluate(ctx, "document.title") },
			wantCode: "LOCAL_BROWSER_DOM_UNAVAILABLE",
			wantParts: []string{
				"not supported in the local desktop browser",
				`device="cloud"`,
				"Do not use AppleScript/osascript",
			},
		},
		{
			name:     "click",
			call:     func() (*Object, error) { return b.Click(ctx, "a", nil, false) },
			wantCode: "LOCAL_BROWSER_SEMANTIC_CONTROL_UNAVAILABLE",
			wantParts: []string{
				"not supported in the local desktop browser",
				`device="cloud"`,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.call()
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			var coded *CodedError
			if !errors.As(err, &coded) {
				t.Fatalf("expected *CodedError, got %T: %v", err, err)
			}
			if coded.Code != tc.wantCode {
				t.Errorf("code = %q, want %q", coded.Code, tc.wantCode)
			}
			for _, part := range tc.wantParts {
				if !strings.Contains(coded.Message, part) {
					t.Errorf("message %q missing %q", coded.Message, part)
				}
			}
			for _, bad := range tc.forbid {
				if strings.Contains(coded.Message, bad) {
					t.Errorf("message %q must not contain %q", coded.Message, bad)
				}
			}
		})
	}
}

func TestNoSandboxScreenDistinguishesInteractiveDesktop(t *testing.T) {
	err := noSandboxScreen()
	var coded *CodedError
	if !errors.As(err, &coded) {
		t.Fatalf("expected *CodedError, got %T", err)
	}
	if coded.Code != "COMPUTER_NO_SCREEN" || coded.Status != 409 {
		t.Fatalf("unexpected code/status: %+v", coded)
	}
	if !strings.Contains(coded.Message, "no interactive desktop or managed browser") {
		t.Errorf("unexpected message: %q", coded.Message)
	}
}

func TestLocalBrowserStatusDoesNotClaimUnverifiedLaunch(t *testing.T) {
	b := &localBrowser{backend: &LocalBackend{}, key: "1"}
	st, err := b.Status(context.Background())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if launched, _ := st.Get("launched"); launched != false {
		t.Errorf("launched = %v, want false", launched)
	}
	if verified, _ := st.Get("verified"); verified != false {
		t.Errorf("verified = %v, want false", verified)
	}
	if pages, _ := st.Get("pages"); pages != 0 {
		t.Errorf("pages = %v, want 0", pages)
	}
}
