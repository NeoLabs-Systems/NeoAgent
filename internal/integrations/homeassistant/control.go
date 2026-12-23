package homeassistant

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
)

const (
	// maxStateReads bounds how many devices are checked at once after a command.
	maxStateReads = 8
	// maxSimilar is how many devices a command without a match suggests.
	maxSimilar = 8
	// Shorter words of a device name count only as whole words of the request.
	minNameWord = 4
)

// controllable are the domains whose entities take commands.
var controllable = []string{"button", "climate", "cover", "fan", "humidifier", "input_boolean", "lawn_mower", "light", "lock", "media_player", "scene", "script", "siren", "switch", "vacuum", "valve", "water_heater"}

// target is a device Home Assistant matched.
type target struct {
	Name any `json:"name"`
	ID   any `json:"entity_id"`
}

// controlResult is what a command came to. Error is set when any device did
// not take it, so the call counts as failed and the rest is still readable.
type controlResult struct {
	Error       string   `json:"error,omitempty"`
	Done        []target `json:"done"`
	Failed      []target `json:"failed,omitempty"`
	Unavailable []target `json:"unavailable,omitempty"`
	Similar     []target `json:"similar,omitempty"`
}

// control hands a command to Home Assistant's own intent handling, which finds
// the device by its name among those exposed to Assist. It takes no command for
// a room as a whole: what a room holds under one domain is mixed (lights wired
// as switches next to sockets and cameras), so that would change more, or less,
// than was asked and still report success.
func (p *provider) control(ctx context.Context, c credentials, args map[string]any) (any, error) {
	intent, err := requireText(args["intent"], "intent")
	if err != nil {
		return nil, err
	}
	if _, err := requireText(args["name"], "name"); err != nil {
		return nil, err
	}
	slots := map[string]any{}
	if extra, ok := args["slots"].(map[string]any); ok {
		for k, v := range extra {
			slots[k] = v
		}
	}
	for k, v := range args {
		if k != "intent" && k != "slots" && v != nil && v != "" {
			slots[k] = v
		}
	}
	answer, err := p.request(ctx, c, requestOptions{method: "POST", path: "/api/intent/handle",
		body: map[string]any{"name": intent, "data": slots, "assistant": "conversation"}})
	if err != nil {
		return nil, err
	}
	response, _ := answer.(map[string]any)
	if kind := integrations.Str(response["response_type"]); response == nil || kind == "error" {
		said := spoken(response)
		if said == "" {
			return nil, errors.New("Home Assistant could not handle this intent.")
		}
		said = "Home Assistant could not do this: " + said
		similar := p.similar(ctx, c, text(slots["name"])+" "+text(slots["area"]))
		if len(similar) == 0 {
			return nil, errors.New(said)
		}
		return controlResult{Error: said + " If one of the similar devices is meant, use home_assistant_call_service with its entity_id.", Done: []target{}, Similar: similar}, nil
	}
	data, _ := response["data"].(map[string]any)
	out := controlResult{Failed: entities(data["failed"])}
	out.Done, out.Unavailable = p.splitReachable(ctx, c, entities(data["success"]))
	switch {
	case len(out.Failed) > 0:
		out.Error = "Home Assistant could not control every matched device."
	case len(out.Unavailable) > 0:
		out.Error = "Not every matched device is reachable right now; those listed as unavailable did not change."
	}
	return out, nil
}

// spoken is the sentence Home Assistant would say.
func spoken(response map[string]any) string {
	speech, _ := response["speech"].(map[string]any)
	plain, _ := speech["plain"].(map[string]any)
	return text(plain["speech"])
}

// entities are the devices of a result list; it also names matched areas.
func entities(list any) []target {
	out := []target{}
	items, _ := list.([]any)
	for _, raw := range items {
		item, _ := raw.(map[string]any)
		if item["type"] == "entity" && text(item["id"]) != "" {
			out = append(out, target{Name: item["name"], ID: item["id"]})
		}
	}
	return out
}

// splitReachable parts the devices that can have taken a command from those
// that cannot: Home Assistant reports success for unavailable ones as well. A
// device whose state cannot be read counts as done, since it took the command.
func (p *provider) splitReachable(ctx context.Context, c credentials, matched []target) (done, unavailable []target) {
	gone := make([]bool, len(matched))
	slots := make(chan struct{}, maxStateReads)
	var wg sync.WaitGroup
	for i, t := range matched {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			answer, err := p.request(ctx, c, requestOptions{method: "GET", path: "/api/states/" + encodeComponent(text(t.ID))})
			if state, ok := answer.(map[string]any); err == nil && ok {
				gone[i] = state["state"] == "unavailable"
			}
		})
	}
	wg.Wait()
	done = []target{}
	for i, t := range matched {
		if gone[i] {
			unavailable = append(unavailable, t)
		} else {
			done = append(done, t)
		}
	}
	return done, unavailable
}

// similar are the devices whose names share most words with what was asked for.
// The words of a device are looked for in the request, not the other way
// round, so a compound such as "Kinderzimmerlicht" finds both of its parts.
func (p *provider) similar(ctx context.Context, c credentials, wanted string) []target {
	answer, err := p.request(ctx, c, requestOptions{method: "GET", path: "/api/states"})
	if err != nil {
		return nil
	}
	wanted = strings.ToLower(wanted)
	whole := nameWords(wanted)
	type match struct {
		target
		words int
	}
	var found []match
	states, _ := answer.([]any)
	for _, raw := range states {
		state, _ := raw.(map[string]any)
		id := text(state["entity_id"])
		if domain, _, _ := strings.Cut(id, "."); !slices.Contains(controllable, domain) {
			continue
		}
		attributes, _ := state["attributes"].(map[string]any)
		name := text(attributes["friendly_name"])
		words := 0
		for _, word := range nameWords(strings.ToLower(name)) {
			if slices.Contains(whole, word) || utf8.RuneCountInString(word) >= minNameWord && strings.Contains(wanted, word) {
				words++
			}
		}
		if words > 0 {
			found = append(found, match{target{Name: name, ID: id}, words})
		}
	}
	slices.SortStableFunc(found, func(a, b match) int { return b.words - a.words })
	var out []target
	for _, m := range found[:min(len(found), maxSimilar)] {
		out = append(out, m.target)
	}
	return out
}

func nameWords(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}
