package tasks

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/publicerr"
)

const (
	// sampleMaxValues and sampleMaxText bound what an editor is offered.
	sampleMaxValues = 200
	sampleMaxText   = 120
	// sampleMaxVisited bounds the walk through a large answer.
	sampleMaxVisited = 20_000
)

// SampleValue is a value a trigger's condition can watch.
type SampleValue struct {
	Path  string `json:"path"`
	Value string `json:"value"`
}

var errNothingToSample = errors.New("The trigger finds nothing at the moment, so there are no values to choose from.")

// SampleTrigger reads what a trigger finds right now and lists its values with
// the paths a condition names them by. The settings are checked like those of
// a task being saved, so an account can only read through its own connections.
func (r *Runtime) SampleTrigger(ctx context.Context, userID int64, agentID, triggerType string, config *jsv.Object) ([]SampleValue, error) {
	a := r.adapter(triggerType)
	if a == nil || a.Poll == nil || a.Poll.Sample == nil || !r.canPoll(a.Poll) {
		return nil, errors.New("This trigger has no values to choose from.")
	}
	agentID, err := r.resolveAgent(ctx, userID, agentID)
	if err != nil {
		return nil, err
	}
	checked, err := a.Validate(r.validation(ctx, userID, agentID, 0), config)
	if err != nil {
		return nil, err
	}
	doc, err := a.Poll.Sample(r.accountTools(ctx, userID, agentID, checked), checked)
	if err != nil {
		return nil, err
	}
	values := sampleValues(doc)
	if len(values) == 0 {
		return nil, errNothingToSample
	}
	return values, nil
}

// sampleValues lists the texts, numbers and switches in decoded JSON, the
// least nested first, so a long list does not crowd out what is beside it.
func sampleValues(doc any) []SampleValue {
	type node struct {
		keys  []string
		value any
	}
	out := []SampleValue{}
	queue := []node{{value: doc}}
	add := func(parent node, key string, value any) {
		if len(queue) < sampleMaxVisited {
			queue = append(queue, node{append(parent.keys[:len(parent.keys):len(parent.keys)], key), value})
		}
	}
	for i := 0; i < len(queue) && len(out) < sampleMaxValues; i++ {
		n := queue[i]
		switch v := n.value.(type) {
		case *jsv.Object:
			for _, key := range v.Keys() {
				add(n, key, v.Val(key))
			}
		case []any:
			for j, value := range v {
				add(n, strconv.Itoa(j), value)
			}
		default:
			text := valueText(v)
			if jsv.Units(text) > sampleMaxText {
				text = jsv.Slice(text, sampleMaxText) + "…"
			}
			out = append(out, SampleValue{Path: pathOf(n.keys), Value: text})
		}
	}
	return out
}

// pathOf writes the path jsonAt reads: dotted, or a JSON pointer when a key
// would not survive that.
func pathOf(keys []string) string {
	dotted := strings.Join(keys, ".")
	plain := !strings.HasPrefix(dotted, "/")
	for _, key := range keys {
		plain = plain && key != "" && !strings.Contains(key, ".")
	}
	if plain {
		return dotted
	}
	var b strings.Builder
	for _, key := range keys {
		b.WriteString("/" + strings.NewReplacer("~", "~0", "/", "~1").Replace(key))
	}
	return b.String()
}

func (r *Runtime) handleSample(w http.ResponseWriter, req *http.Request, userID int64) {
	body, err := decodeTaskObject(req)
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]any{"error": "Invalid JSON body"})
		return
	}
	values, err := r.SampleTrigger(req.Context(), userID, r.agentFromRequestOrBody(req, userID, body),
		jsv.Trim(jsv.Text(body.Val("triggerType"))), asObject(body.Val("triggerConfig")))
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]any{"error": publicerr.Sanitize(err.Error(), "", "")})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"values": values})
}
