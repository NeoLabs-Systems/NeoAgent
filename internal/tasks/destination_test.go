package tasks

import (
	"context"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// reachableChats is a messaging side that knows some chats.
type reachableChats struct {
	sentMessages
	chats []AccessTarget
}

func (m *reachableChats) AccessTargets(_ context.Context, _ int64, _, platform string) ([]AccessTarget, error) {
	var out []AccessTarget
	for _, t := range m.chats {
		if platform == "" || t.Platform == platform {
			out = append(out, t)
		}
	}
	return out, nil
}

func runtimeWithChats(t *testing.T) *Runtime {
	t.Helper()
	rt, _ := runtimeForTriggers(t)
	rt.cfg.Messaging = &reachableChats{chats: []AccessTarget{
		{Platform: "telegram", PlatformLabel: "Telegram", To: "42", Label: "Family"},
		{Platform: "matrix", PlatformLabel: "Matrix", To: "!room:example.org", Label: "Ops"},
		{Platform: "discord", PlatformLabel: "Discord", To: "1", Label: "general"},
		{Platform: "discord", PlatformLabel: "Discord", To: "2", Label: "General"},
	}}
	return rt
}

func destinationOf(task *jsv.Object) string {
	config := asObject(task.Val("taskConfig"))
	if target := notifyTargetOf(config.Val("notifyPlatform"), config.Val("notifyTo")); target != nil {
		return target.Platform + ":" + target.To
	}
	return ""
}

func TestDeliverToSetsKeepsAndClearsTheDestination(t *testing.T) {
	rt, ctx := runtimeWithChats(t), context.Background()
	created, err := rt.CreateTask(ctx, 1, "main", object(t, `{"name":"Recap","prompt":"go","triggers":[],"until":"May","deliverTo":"telegram:42"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := destinationOf(created); got != "telegram:42" {
		t.Fatalf("created with %q", got)
	}
	id := int64(jsv.Number(created.Val("id")))
	for _, step := range []struct{ updates, want string }{
		{`{"name":"Renamed"}`, "telegram:42"},
		{`{"deliverTo":"matrix:!room:example.org"}`, "matrix:!room:example.org"},
		{`{"deliverTo":"Telegram:family"}`, "telegram:42"},
		{`{"deliverTo":{"platform":"signal","to":"7"}}`, "signal:7"},
		{`{"deliverTo":"default"}`, ""},
	} {
		updated, err := rt.UpdateTask(ctx, id, 1, object(t, step.updates))
		if err != nil {
			t.Fatalf("%s: %v", step.updates, err)
		}
		if got := destinationOf(updated); got != step.want {
			t.Errorf("%s: delivers to %q, want %q", step.updates, got, step.want)
		}
		if config := asObject(updated.Val("taskConfig")); config.Val("until") != "May" || config.Val("prompt") != "go" {
			t.Errorf("%s: lost settings: %s", step.updates, jsv.Stringify(config))
		}
	}
}

func TestDeliverToRefusesWhatCannotBeReached(t *testing.T) {
	rt, ctx := runtimeWithChats(t), context.Background()
	for to, want := range map[string]string{
		"telegram:999":    "not a chat",
		"telegram":        "platform:chat",
		"discord:general": "2 chats are called",
	} {
		input := jsv.NewObject().Set("name", "Recap").Set("prompt", "go").Set("triggers", []any{}).Set("deliverTo", to)
		if _, err := rt.CreateTask(ctx, 1, "main", input); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", to, err)
		}
	}
	input := object(t, `{"name":"Wake","prompt":"go","triggers":[],"deliverTo":"telegram:42"}`)
	if _, err := rt.CreateWakingTask(ctx, 1, "main", input, "origin"); err != errWakingDestination {
		t.Errorf("waking routine: %v", err)
	}
	checkIn := object(t, `{"checkInHere":true,"notifyPlatform":"telegram","notifyTo":"42"}`)
	for to, want := range map[string]error{"telegram:42": nil, "matrix:Ops": errCheckInDestination, "default": errCheckInDestination} {
		if err := rt.setDestination(ctx, 1, "main", checkIn.Clone(), jsv.NewObject().Set("deliverTo", to), false); err != want {
			t.Errorf("check-in to %s: %v", to, err)
		}
	}
}

func TestBlocksForAgentListDestinations(t *testing.T) {
	rt := runtimeWithChats(t)
	blocks, err := rt.BlocksForAgent(context.Background(), 1, "main", "family")
	if err != nil {
		t.Fatal(err)
	}
	list, _ := blocks.Val("destinations").([]any)
	if len(list) != 1 || list[0].(*jsv.Object).Val("deliver_to") != "telegram:42" {
		t.Fatalf("destinations: %s", jsv.Stringify(blocks.Val("destinations")))
	}
}
