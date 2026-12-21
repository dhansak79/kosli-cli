package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func goldenJsonContains(t *testing.T, output string, path string, want any) {
	var data any
	err := json.Unmarshal([]byte(output), &data)
	require.NoError(t, err, "invalid JSON in command output")

	if path != "" {
		data = parseJsonData(data, path, t)
	}
	checkGoldenJSONValue(t, data, path, want)
}

func checkGoldenJSONValue(t *testing.T, data any, path string, want any) {
	switch want {
	case "[]", "empty":
		list, ok := data.([]any)
		require.True(t, ok, "expected array at root")
		require.Equal(t, 0, len(list), "expected empty array")
	case "non-empty":
		list, ok := data.([]any)
		require.True(t, ok, "expected array at root")
		require.Greater(t, len(list), 0, "expected non-empty array")
	case "{}":
		obj, ok := data.(map[string]any)
		require.True(t, ok, "expected object at root")
		require.Equal(t, 0, len(obj), "expected empty object")
	case "not-nil":
		require.NotNil(t, data, "expected non-nil value at path %s", path)
	default:
		if wantStr, ok := want.(string); ok && strings.HasPrefix(wantStr, "length:") {
			checkGoldenJSONArrayLength(t, data, path, wantStr)
			return
		}
		require.Equal(t, want, data, "unexpected value at path %s", path)
	}
}

func checkGoldenJSONArrayLength(t *testing.T, data any, path string, want string) {
	expectedLength, err := strconv.Atoi(strings.TrimPrefix(want, "length:"))
	require.NoError(t, err, "invalid length specification: %s", want)
	list, ok := data.([]any)
	require.True(t, ok, "expected array at path %s", path)
	require.Equal(t, expectedLength, len(list), "unexpected array length at path %s", path)
}

func parseJsonData(data any, path string, t *testing.T) any {
	current := data
	segments := strings.Split(path, ".")
	for _, seg := range segments {
		if strings.HasPrefix(seg, "[") && strings.HasSuffix(seg, "]") {
			// list index
			idxStr := seg[1 : len(seg)-1]
			idx, err := strconv.Atoi(idxStr)
			require.NoError(t, err, "invalid array index in path: %s", seg)

			list, ok := current.([]any)
			require.True(t, ok, "expected array at %s", seg)
			require.True(t, idx >= 0 && idx < len(list), "index %d out of range", idx)
			current = list[idx]
		} else {
			// map lookup
			m, ok := current.(map[string]any)
			require.True(t, ok, "expected object at %s", seg)

			val, exists := m[seg]
			require.True(t, exists, "missing key %s", seg)
			current = val
		}
	}
	return current
}

func TestGoldenJSONChecks(t *testing.T) {
	const output = `{"items":[{"name":"value"}],"empty":[],"object":{},"missing":null}`
	tests := []struct {
		name string
		path string
		want any
	}{
		{name: "path through array", path: "items.[0].name", want: "value"},
		{name: "array length", path: "items", want: "length:1"},
		{name: "non-empty array", path: "items", want: "non-empty"},
		{name: "empty array", path: "empty", want: "[]"},
		{name: "empty array alias", path: "empty", want: "empty"},
		{name: "empty object", path: "object", want: "{}"},
		{name: "non-nil value", path: "items.[0]", want: "not-nil"},
		{name: "explicit null", path: "missing", want: nil},
		{name: "object value", path: "items.[0]", want: map[string]any{"name": "value"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			goldenJsonContains(t, output, tt.path, tt.want)
		})
	}
}

func TestGoldenJSONIndexBounds(t *testing.T) {
	const output = `{"items":["first"]}`
	// require stops the current test on failure. Capture the diagnostic in a child.
	if index := os.Getenv("KOSLI_TEST_INVALID_INDEX"); index != "" {
		goldenJsonContains(t, output, "items.["+index+"]", "first")
		return
	}
	goldenJsonContains(t, output, "items.[0]", "first")
	for _, index := range []string{"-1", "1"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestGoldenJSONIndexBounds$")
		cmd.Env = append(os.Environ(), "KOSLI_TEST_INVALID_INDEX="+index)
		got, err := cmd.CombinedOutput()
		require.Error(t, err)
		require.NotContains(t, string(got), "panic:")
		require.Contains(t, string(got), "index "+index+" out of range")
	}
}
