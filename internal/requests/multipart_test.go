package requests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateMultipartRequestBody(t *testing.T) {
	field := FormItem{Type: "field", FieldName: "data", Content: "some text"}
	t.Run("one field", func(t *testing.T) {
		contentType, _, _, err := createMultipartRequestBody([]FormItem{field})
		require.NoError(t, err)
		require.True(t, strings.HasPrefix(contentType, "multipart/form-data; boundary="))
	})
	t.Run("a field and a file", func(t *testing.T) {
		file := FormItem{Type: "file", FieldName: "upload", Content: multipartFixturePath(t)}
		contentType, _, _, err := createMultipartRequestBody([]FormItem{field, file})
		require.NoError(t, err)
		require.True(t, strings.HasPrefix(contentType, "multipart/form-data; boundary="))
	})
}

func TestCreateMultipartRequestBodyRejectsInvalidItems(t *testing.T) {
	cases := []struct {
		name string
		item FormItem
	}{
		{name: "missing file", item: FormItem{Type: "file", FieldName: "upload", Content: filepath.Join(t.TempDir(), "missing.txt")}},
		{name: "unsupported field content", item: FormItem{Type: "field", FieldName: "data", Content: make(chan string)}},
		// A misspelled form item type must fail rather than silently drop the part.
		{name: "unknown item type", item: FormItem{Type: "file_bytes", FieldName: "attachment_file", Content: "a/path"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := createMultipartRequestBody([]FormItem{tc.item})
			require.Error(t, err)
		})
	}
}

func TestMultipartFieldJSON_IsCompact(t *testing.T) {
	formItems := []FormItem{{
		Type:      "field",
		FieldName: "data_json",
		Content:   map[string]any{"key": "value", "nested": map[string]any{"a": 1}},
	}}
	_, body, jsonFields, err := createMultipartRequestBody(formItems)
	require.NoError(t, err)
	require.NotContains(t, body.String(), "    ", "multipart JSON field should not contain indentation")

	// The JSON stored for logging also uses the compact form.
	rawJSON := string(jsonFields["data_json"].([]byte))
	require.NotContains(t, rawJSON, "\n", "multipart JSON field should be on a single line")
}

func multipartFixturePath(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "upload.txt")
	require.NoError(t, os.WriteFile(path, []byte("multipart fixture"), 0o600))
	return path
}
