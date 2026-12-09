package a2ui

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
)

// Choices is a question with options to tap, written by the agent.
type Choices struct {
	Question string
	Options  []string
	// Multi lets the person pick several options and send them with a button
	// labelled SendLabel.
	Multi     bool
	SendLabel string
}

// answerPath is where a multiple-choice question keeps the picked options.
const answerPath = "/answer"

// Surface builds the question: one button per option, or for Multi a
// multiple-selection picker and a send button.
func (q Choices) Surface() (Surface, error) {
	question := strings.TrimSpace(q.Question)
	if question == "" || textLen(question) > 200 {
		return Surface{}, errors.New("question must be between 1 and 200 characters")
	}
	if len(q.Options) < 2 || len(q.Options) > 12 {
		return Surface{}, errors.New("choices must have between 2 and 12 options")
	}
	labels := make([]string, len(q.Options))
	seen := map[string]bool{}
	for i, label := range q.Options {
		label = strings.TrimSpace(label)
		key := strings.ToLower(label)
		if label == "" || seen[key] || textLen(label) > 100 {
			return Surface{}, errors.New("choices must be distinct labels of 1 to 100 characters")
		}
		seen[key] = true
		labels[i] = label
	}
	components := []Component{
		{"id": RootID, "component": "Column"},
		{"id": "question", "component": "Text", "text": question},
	}
	if q.Multi {
		return q.multiSurface(components, labels)
	}
	children := []any{"question"}
	for i, label := range labels {
		id := fmt.Sprintf("choice_%d", i+1)
		children = append(children, id)
		components = append(components,
			Component{"id": id, "component": "Button", "child": id + "_label",
				"action": map[string]any{"event": map[string]any{"name": "answer"}}},
			Component{"id": id + "_label", "component": "Text", "text": label},
		)
	}
	components[0]["children"] = children
	return Surface{Components: components}, nil
}

func (q Choices) multiSurface(components []Component, labels []string) (Surface, error) {
	send := strings.TrimSpace(q.SendLabel)
	if send == "" || textLen(send) > 40 {
		return Surface{}, errors.New("a multiple choice needs send_label, the send button's text in the user's language, at most 40 characters")
	}
	options := make([]any, len(labels))
	for i, label := range labels {
		options[i] = map[string]any{"label": label, "value": fmt.Sprintf("choice_%d", i+1)}
	}
	components[0]["children"] = []any{"question", "pick", "send"}
	components = append(components,
		Component{"id": "pick", "component": "ChoicePicker", "variant": "multipleSelection",
			"value": map[string]any{"@path": answerPath}, "options": options},
		Component{"id": "send", "component": "Button", "variant": "primary", "child": "send_label",
			"action": map[string]any{"event": map[string]any{"name": "answer",
				"context": map[string]any{"answer": map[string]any{"@path": answerPath}}}}},
		Component{"id": "send_label", "component": "Text", "text": send},
	)
	return Surface{Components: components, DataModel: map[string]any{"answer": []any{}}}, nil
}

func textLen(s string) int { return len(utf16.Encode([]rune(s))) }
