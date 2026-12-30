package ai

import (
	"encoding/base64"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// imageTokens is the estimate for one image. Providers bill an image by its
// pixels, not by the length of its base64, and a screenshot lands around this.
const imageTokens = 1600

// ImagePart is an image in the form every provider adapter reads.
func ImagePart(mime string, data []byte) map[string]any {
	return map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)}}
}

func textPart(text string) map[string]any {
	return map[string]any{"type": "text", "text": text}
}

func isImagePart(part any) bool {
	_, _, ok := llm.ImagePart(part)
	return ok
}

// ReplaceImageParts returns the content with every image part replaced by a
// note, and how many there were. The content given is left as it is.
func ReplaceImageParts(content any, note string) (any, int) {
	parts, ok := content.([]any)
	if !ok {
		return content, 0
	}
	var out []any
	replaced := 0
	for i, part := range parts {
		if !isImagePart(part) {
			continue
		}
		if out == nil {
			out = append([]any{}, parts...)
		}
		out[i] = textPart(note)
		replaced++
	}
	if out == nil {
		return content, 0
	}
	return out, replaced
}
