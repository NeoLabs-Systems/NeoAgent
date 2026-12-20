package agent

import (
	"fmt"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
)

// A progress line the user read reaches the run's next turn as context, and
// only once; it is not steering, so a run that answered is not kept open.
func TestShownProgressReachesTheNextTurnOnce(t *testing.T) {
	e := &Engine{}
	r := &Run{ID: "run-p", UserID: 1, Delivery: &Delivery{}}
	c := &runControls{e: e, r: r}
	s := &ai.Session{}

	r.noteShownUpdate("nothing solid found yet on the price")
	if c.HasPendingSteering() {
		t.Fatal("a shown update must not count as pending steering")
	}
	c.ApplySteering(s)
	if len(s.Messages) != 1 || s.Messages[0].Role != "system" || !strings.Contains(fmt.Sprint(s.Messages[0].Content), "nothing solid found yet on the price") {
		t.Fatalf("messages = %+v", s.Messages)
	}
	c.ApplySteering(s)
	if len(s.Messages) != 1 {
		t.Fatalf("the update was read twice: %+v", s.Messages)
	}
}
