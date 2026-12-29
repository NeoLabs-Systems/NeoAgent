package tasks

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// A routine's destination is the chat its results go to. It is stored in the
// task config as notifyPlatform and notifyTo; without them the results go to
// the default channel, the chat last used with the agent. The app writes the
// two keys itself, everyone else sets deliverTo and leaves the storing to
// setDestination.

// defaultDestination as deliverTo returns a routine to the default channel.
const defaultDestination = "default"

const (
	maxListedTargets     = 80 // in the app's picker
	maxAgentDestinations = 40 // in what the model reads
	maxDestinationName   = 80
)

var (
	errWakingDestination  = errors.New("This routine wakes a conversation and has no result of its own to deliver, so it takes no destination.")
	errCheckInDestination = errors.New("A private check-in stays in the chat it was agreed in.")
)

// deliverToText is a destination as deliverTo names it: "platform:chat".
func (t AccessTarget) deliverToText() string { return t.Platform + ":" + t.To }

// setDestination applies the deliverTo of a request to a task config; a
// request without one leaves the config alone. deliverTo is "default", a
// destination the agent can reach as "platform:chat" (its id or its name), or
// { platform, to } for a chat the caller already knows to be right.
func (r *Runtime) setDestination(ctx context.Context, userID int64, agentID string, taskConfig, input *jsv.Object, wakes bool) error {
	requested, ok := firstSet(input, "deliverTo", "deliver_to")
	if !ok {
		return nil
	}
	target, err := r.requestedDestination(ctx, userID, agentID, requested)
	if err != nil {
		return err
	}
	if target != nil && wakes {
		return errWakingDestination
	}
	if taskConfig.Val("checkInHere") == true {
		present := notifyTargetOf(taskConfig.Val("notifyPlatform"), taskConfig.Val("notifyTo"))
		if target == nil || present == nil || *target != *present {
			return errCheckInDestination
		}
	}
	if target == nil {
		taskConfig.Delete("notifyPlatform")
		taskConfig.Delete("notifyTo")
		return nil
	}
	taskConfig.Set("notifyPlatform", target.Platform).Set("notifyTo", target.To)
	return nil
}

// requestedDestination reads a deliverTo; nil is the default channel.
func (r *Runtime) requestedDestination(ctx context.Context, userID int64, agentID string, requested any) (*Target, error) {
	text, ok := requested.(string)
	if !ok {
		chat := asObject(requested)
		if target := notifyTargetOf(chat.Val("platform"), chat.Val("to")); target != nil {
			return target, nil
		}
		return nil, errors.New("A destination needs a platform and a chat.")
	}
	text = strings.TrimSpace(text)
	if strings.EqualFold(text, defaultDestination) {
		return nil, nil
	}
	return r.findDestination(ctx, userID, agentID, text)
}

// findDestination looks a "platform:chat" up among the chats the agent can
// reach, so that a guessed one is refused now instead of losing every result.
func (r *Runtime) findDestination(ctx context.Context, userID int64, agentID, text string) (*Target, error) {
	platform, chat, _ := strings.Cut(text, ":")
	platform, chat = strings.ToLower(strings.TrimSpace(platform)), strings.TrimSpace(chat)
	if platform == "" || chat == "" {
		return nil, fmt.Errorf("%q is no destination. Write it as platform:chat.", text)
	}
	if r.cfg.Messaging == nil {
		return nil, errors.New("No messaging channel is available to deliver to.")
	}
	reachable, err := r.cfg.Messaging.AccessTargets(ctx, userID, agentID, platform)
	if err != nil {
		return nil, err
	}
	var named []Target
	for _, t := range reachable {
		if t.Platform != platform {
			continue
		}
		if t.To == chat {
			return &Target{Platform: t.Platform, To: t.To}, nil
		}
		if strings.EqualFold(t.Label, chat) {
			named = append(named, Target{Platform: t.Platform, To: t.To})
		}
	}
	switch len(named) {
	case 0:
		return nil, fmt.Errorf("%q is not a chat this agent is known to reach.", text)
	case 1:
		return &named[0], nil
	}
	return nil, fmt.Errorf("%d chats are called %q. Name the one you mean by its id.", len(named), chat)
}

// matchingTargets are the targets whose texts contain query.
func matchingTargets(targets []AccessTarget, query string) []AccessTarget {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return targets
	}
	return slices.DeleteFunc(targets, func(t AccessTarget) bool {
		return !strings.Contains(strings.ToLower(t.PlatformLabel+" "+t.Label+" "+t.Subtitle+" "+t.To), query)
	})
}

// addDestinations lists the chats a routine can deliver to as the model reads
// them. Not being able to list them does not keep the rest from it.
func (r *Runtime) addDestinations(ctx context.Context, out *jsv.Object, userID int64, agentID, query string) {
	if r.cfg.Messaging == nil {
		return
	}
	targets, err := r.cfg.Messaging.AccessTargets(ctx, userID, agentID, "")
	if err != nil {
		r.log.Warn("delivery destinations cannot be listed", "error", err)
		return
	}
	targets = matchingTargets(targets, query)
	listed := []any{}
	for _, t := range targets[:min(len(targets), maxAgentDestinations)] {
		listed = append(listed, jsv.NewObject().Set("deliver_to", t.deliverToText()).
			Set("name", jsv.Slice(t.Label, maxDestinationName)).Set("about", t.Subtitle))
	}
	out.Set("destinations", listed)
	if more := len(targets) - len(listed); more > 0 {
		out.Set("moreDestinations", fmt.Sprintf("%d more; narrow them with query", more))
	}
}
