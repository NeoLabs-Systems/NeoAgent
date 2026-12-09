package runtimeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/daytona"
)

// A Daytona key Daytona rejects is a bad setting: answering 401 would sign
// the user out of NeoAgent.
func TestRejectedDaytonaKeyIsNotASignOut(t *testing.T) {
	c := &ComputerAPI{}
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		rec := httptest.NewRecorder()
		c.sendError(rec, fmt.Errorf("connect: %w", &daytona.Error{Status: status, Message: "Daytona did not accept the API key."}))
		var body struct{ Code string }
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if rec.Code != http.StatusUnprocessableEntity || body.Code != "DAYTONA_KEY_REJECTED" {
			t.Fatalf("Daytona %d answered %d %q", status, rec.Code, body.Code)
		}
	}
	rec := httptest.NewRecorder()
	c.sendError(rec, &daytona.Error{Status: http.StatusServiceUnavailable, Message: "down"})
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("Daytona outage answered %d", rec.Code)
	}
}
