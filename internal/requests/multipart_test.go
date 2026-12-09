package requests

import (
	"io"
	"mime"
	"mime/multipart"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateMultipartRequestBody(t *testing.T) {
	field := FormItem{Type: "field", FieldName: "data", Content: "some text"}
	t.Run("one field", func(t *testing.T) {
		form := readTestMultipartForm(t, []FormItem{field})
		require.Equal(t, []string{`"some text"`}, form.Value["data"])
		require.Empty(t, form.File)
	})
	t.Run("a field and a file", func(t *testing.T) {
		path := multipartFixturePath(t)
		file := FormItem{Type: "file", FieldName: "upload", Content: path}
		form := readTestMultipartForm(t, []FormItem{field, file})

		require.Equal(t, []string{`"some text"`}, form.Value["data"])
		require.Len(t, form.File["upload"], 1)
		attachment := form.File["upload"][0]
		require.Equal(t, filepath.Base(path), attachment.Filename)
		reader, err := attachment.Open()
		require.NoError(t, err)
		t.Cleanup(func() { _ = reader.Close() })
		content, err := io.ReadAll(reader)
		require.NoError(t, err)
		require.Equal(t, "multipart fixture", string(content))
	})
}

func readTestMultipartForm(t *testing.T, items []FormItem) *multipart.Form {
	t.Helper()
	contentType, body, _, err := createMultipartRequestBody(items)
	require.NoError(t, err)
	mediaType, params, err := mime.ParseMediaType(contentType)
	require.NoError(t, err)
	require.Equal(t, "multipart/form-data", mediaType)
	form, err := multipart.NewReader(body, params["boundary"]).ReadForm(4096)
	require.NoError(t, err)
	t.Cleanup(func() { _ = form.RemoveAll() })
	return form
}

func TestCreateMultipartRequestBodyRejectsInvalidItems(t *testing.T) {
	cases := []struct {
		name string
		item FormItem
	}{
		{name: "missing file", item: FormItem{Type: "file", FieldName: "upload", Content: filepath.Join(t.TempDir(), "missing.txt")}},
		{name: "directory supplied as a file", item: FormItem{Type: "file", FieldName: "upload", Content: t.TempDir()}},
		{name: "file content is not a path", item: FormItem{Type: "file", FieldName: "upload", Content: []byte("data")}},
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
