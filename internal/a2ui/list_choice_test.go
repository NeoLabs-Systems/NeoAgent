package a2ui

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestPickPreservesListAtAFilledChoicePath(t *testing.T) {
	base := strings.ReplaceAll(choiceSurface, `"/time"`, `"/items/1/time"`)
	base = strings.Replace(base, `"dataModel":{"time":["fri"]}`, `"dataModel":{"items":[{"keep":"marker"},{"time":["fri"]}]}`, 1)
	s := mustSurface(t, base)
	if err := s.Validate(DefaultLimits); err != nil {
		t.Fatal(err)
	}
	f, err := s.Project()
	if err != nil {
		t.Fatal(err)
	}
	choice, ok := f.Choice()
	if !ok {
		t.Fatal("expected a single choice")
	}
	answer, err := f.Pick(choice, []string{"sat"}, time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	items, ok := answer.DataModel["items"].([]any)
	if !ok || len(items) != 2 {
		t.Fatalf("array binding was replaced: %#v", answer.DataModel)
	}
	if marker, _ := Lookup(answer.DataModel, "/items/0/keep"); marker != "marker" {
		t.Fatalf("unrelated item was changed: %v", marker)
	}
	if !reflect.DeepEqual(answer.Action.Context["time"], []any{"sat"}) {
		t.Fatalf("action does not include the selected time: %+v", answer)
	}
	if original, _ := Lookup(f.Initial(), "/items/1/time/0"); original != "fri" {
		t.Fatalf("the initial choice changed: %v", original)
	}
}

func TestPickRejectsMissingListPosition(t *testing.T) {
	base := strings.ReplaceAll(choiceSurface, `"/time"`, `"/items/4/time"`)
	base = strings.Replace(base, `"dataModel":{"time":["fri"]}`, `"dataModel":{"items":[{"time":["fri"]}]}`, 1)
	f, err := mustSurface(t, base).Project()
	if err != nil {
		t.Fatal(err)
	}
	choice, ok := f.Choice()
	if !ok {
		t.Fatal("expected a single choice")
	}
	if _, err := f.Pick(choice, []string{"sat"}, time.Unix(0, 0)); !errors.Is(err, ErrNoSuchChoice) {
		t.Fatalf("accepted a nonexistent array index: %v", err)
	}
}
