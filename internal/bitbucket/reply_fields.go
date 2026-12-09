package bitbucket

import (
	"fmt"
	"time"
)

// parseRFC3339NanoTimestamp parses a timestamp string in RFC3339Nano format and returns its Unix timestamp.
// The fieldName parameter is used for error messages to identify which field failed to parse.
// An empty string gives 0: the field was missing.
func parseRFC3339NanoTimestamp(timestampStr, fieldName string) (int64, error) {
	if timestampStr == "" {
		return 0, nil
	}
	parsedTime, err := time.Parse(time.RFC3339Nano, timestampStr)
	if err != nil {
		return 0, fmt.Errorf("failed to parse %s timestamp: %w", fieldName, err)
	}
	return parsedTime.Unix(), nil
}

// str, obj and boolean read a field from a decoded JSON object, giving the
// zero value when it is missing, null or of another type.
func str(m map[string]any, key string) string {
	v, _ := m[key].(string)
	return v
}

func obj(m map[string]any, key string) map[string]any {
	v, _ := m[key].(map[string]any)
	return v
}

func boolean(m map[string]any, key string) bool {
	v, _ := m[key].(bool)
	return v
}

// objects reads a list of objects. A missing list is empty, but an item that
// is not an object is an error: it is an entry we can't read. owner says what
// the list belongs to.
func objects(m map[string]any, key, owner string) ([]map[string]any, error) {
	items, _ := m[key].([]any)
	out := make([]map[string]any, len(items))
	for i, item := range items {
		o, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s[%d] for %s in the Bitbucket reply is null or not an object", key, i, owner)
		}
		out[i] = o
	}
	return out, nil
}
