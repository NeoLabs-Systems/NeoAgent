package tokenapp

import (
	"encoding/json"
	"math"
)

// PositiveInteger decodes a positive integer argument without lossy stringification.
// JSON decoders in the tool runtimes use both json.Number and float64.
// Do not convert through fmt.Sprint: large IDs then become 1.23e+07.
func PositiveInteger(value any) (int64, bool) {
	var n int64
	switch v := value.(type) {
	case int:
		n = int64(v)
	case int64:
		n = v
	case float64:
		if math.Trunc(v) != v || v < 1 || v > (1<<53)-1 {
			return 0, false
		}
		n = int64(v)
	case json.Number:
		var err error
		n, err = v.Int64()
		if err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	return n, n > 0
}
