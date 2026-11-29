package a2ui

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
)

// ChoiceQuestion builds a single-choice surface from user-facing text.
func ChoiceQuestion(question string, choices []string) (Surface, error) {
	question = strings.TrimSpace(question)
	if question == "" || len(utf16.Encode([]rune(question))) > 200 {
		return Surface{}, errors.New("question must be between 1 and 200 characters")
	}
	if len(choices) < 2 || len(choices) > 12 {
		return Surface{}, errors.New("choices must have between 2 and 12 options")
	}
	children := []any{"question"}
	components := []Component{
		{"id": RootID, "component": "Column"},
		{"id": "question", "component": "Text", "text": question},
	}
	seen := map[string]bool{}
	for i, label := range choices {
		label = strings.TrimSpace(label)
		key := strings.ToLower(label)
		if label == "" || seen[key] || len(utf16.Encode([]rune(label))) > 100 {
			return Surface{}, errors.New("choices must be distinct labels of 1 to 100 characters")
		}
		seen[key] = true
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
