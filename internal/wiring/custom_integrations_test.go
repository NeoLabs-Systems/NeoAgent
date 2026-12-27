package wiring

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/agentscope"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/custom"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/integrationstest"
	"github.com/NeoLabs-Systems/neoagent/internal/tasks"
	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

type answering string

func (a answering) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(a))), Request: r}, nil
}

// Triggers only read jsv values. Providers answer with Go maps, which used to
// reach them as they were and looked like an empty answer.
func TestTaskTriggersCanReadIntegrationAnswers(t *testing.T) {
	var service *custom.Service
	s := integrationstest.New(t, func(svc *integrations.Services) []integrations.Provider {
		svc.HTTP = &http.Client{Transport: answering(`[{"id":1}]`)}
		service = custom.NewService(svc, nil, func(context.Context, int64) bool { return false })
		return nil
	}, integrations.Hooks{UserProviders: func(ctx context.Context, userID int64) ([]integrations.Provider, error) {
		return service.Providers(ctx, userID)
	}})
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	f, err := z.Create("integration.json")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write([]byte(`{"manifestVersion":1,"name":"demo","label":"Demo","description":"d","baseUrl":"https://api.example.com",
		"triggers":[{"id":"state","label":"State","request":{"path":"/state"},"items":"0.id"},{"id":"added","label":"Added","request":{"path":"/items"},"itemId":"id"}]}`))
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := service.Install(ctx, 1, archive.Bytes()); err != nil {
		t.Fatal(err)
	}
	connection := s.Connect(t, 1, "custom_demo", "api", "me", `{"fields":{}}`)

	a := taskIntegrationsAdapter{mgr: s.Mgr, custom: service}
	out, err := a.ExecuteTool(ctx, 1, s.MainAgent(t, 1), custom.PollTool("custom_demo"), jsv.NewObject().Set("trigger", "added"))
	if err != nil {
		t.Fatal(err)
	}
	answer, ok := out.(*jsv.Object)
	if !ok {
		t.Fatalf("a trigger got %T: %v", out, out)
	}
	if items, _ := answer.Val("items").([]any); len(items) != 1 {
		t.Errorf("items = %v", answer.Val("items"))
	}
	if err := a.CheckCustomTrigger(ctx, 1, "custom_demo", "added", jsv.NewObject()); err != nil {
		t.Error(err)
	}
	if err := a.CheckCustomTrigger(ctx, 2, "custom_demo", "added", jsv.NewObject()); err == nil {
		t.Error("another account may use the trigger")
	}

	// The task editor's list of values, read through the account's connection.
	rt := tasks.New(tasks.Config{DB: s.DB, Box: s.Box, Integrations: a, Agents: agentScopeAdapter{r: agentscope.Resolver{DB: s.DB}}})
	sample := func(user int64, trigger string) ([]tasks.SampleValue, error) {
		return rt.SampleTrigger(ctx, user, "", "custom_integration", jsv.NewObject().Set("connectionId", float64(connection)).Set("trigger", trigger))
	}
	for trigger, want := range map[string]string{"state": "[{ 1}]", "added": "[{id 1}]"} {
		if values, err := sample(1, trigger); err != nil || fmt.Sprint(values) != want {
			t.Errorf("%s: %v %v, want %s", trigger, values, err, want)
		}
	}
	if values, err := sample(2, "state"); err == nil {
		t.Errorf("another account read %v", values)
	}
}
