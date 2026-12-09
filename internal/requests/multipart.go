package requests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
)

type FormItem struct {
	Type      string
	FieldName string
	Content   any
}

// createMultipartRequestBody processes a list of FormItem and returns:
// - the multipart form content type
// - request body for the multipart form in the form of bytes.Buffer
// - a map of the JSON fields to log during dry-run
// - error, if any occurred

func createMultipartRequestBody(items []FormItem) (string, *bytes.Buffer, map[string]any, error) {
	body := &bytes.Buffer{}
	form := multipartForm{
		writer:     multipart.NewWriter(body),
		jsonFields: make(map[string]any),
	}
	defer form.close()

	for _, item := range items {
		if err := form.writeItem(item); err != nil {
			return "", body, nil, err
		}
	}
	return form.writer.FormDataContentType(), body, form.jsonFields, nil
}

type multipartForm struct {
	writer     *multipart.Writer
	jsonFields map[string]any
	files      []*os.File
}

func (form *multipartForm) close() {
	for i := len(form.files) - 1; i >= 0; i-- {
		file := form.files[i]
		if err := file.Close(); err != nil {
			fmt.Printf("warning: failed to close file %s: %v\n", file.Name(), err)
		}
	}
	if err := form.writer.Close(); err != nil {
		fmt.Printf("warning: failed to close multipart writer: %v\n", err)
	}
}

func (form *multipartForm) writeItem(item FormItem) error {
	switch item.Type {
	case "field":
		return form.writeField(item)
	case "file":
		return form.writeFile(item)
	default:
		// Skipping silently would post a body with a part missing, and a
		// caller that recorded a checksum for that part would never know.
		return fmt.Errorf("form item %s: unknown type %q", item.FieldName, item.Type)
	}
}

func (form *multipartForm) writeField(item FormItem) error {
	part, err := form.writer.CreateFormField(item.FieldName)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(item.Content)
	if err != nil {
		return err
	}
	if _, err := part.Write(payload); err != nil {
		return err
	}
	form.jsonFields[item.FieldName] = payload
	return nil
}

func (form *multipartForm) writeFile(item FormItem) error {
	filename, ok := item.Content.(string)
	if !ok {
		return fmt.Errorf("form item %s: file content must be a path", item.FieldName)
	}
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	form.files = append(form.files, file)

	part, err := form.writer.CreateFormFile(item.FieldName, filepath.Base(filename))
	if err != nil {
		return err
	}
	_, err = io.Copy(part, file)
	return err
}
