package main

import (
	"encoding/json"
	"maps"
	"net/http"
	"regexp"
	"strings"
)

func mockRename(w http.ResponseWriter, r *http.Request, pattern *regexp.Regexp) (string, bool) {
	var payload struct {
		Name string `json:"new_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return "", false
	}
	if !pattern.MatchString(payload.Name) {
		mockInvalidName(w, "new_name", payload.Name, pattern.String())
		return "", false
	}
	return payload.Name, true
}

func mockMatchesTags(tags map[string]string, filters []string) bool {
	for _, filter := range filters {
		key, value, hasValue := strings.Cut(filter, ":")
		got, exists := tags[key]
		if !exists {
			return false
		}
		if hasValue && got != value {
			return false
		}
	}
	return true
}

func (mock *kosliMock) tagResource(w http.ResponseWriter, r *http.Request) {
	tags := mock.resourceTags(w, r)
	if tags == nil {
		return
	}
	var payload struct {
		Set    map[string]string `json:"set_tags"`
		Remove []string          `json:"remove_tags"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if *tags == nil {
		*tags = make(map[string]string)
	}
	maps.Copy(*tags, payload.Set)
	for _, key := range payload.Remove {
		delete(*tags, key)
	}
	mockJSON(w, http.StatusOK, *tags)
}

func (mock *kosliMock) resourceTags(w http.ResponseWriter, r *http.Request) *map[string]string {
	switch r.PathValue("resource") {
	case "flow", "flows":
		if flow := mock.findFlow(w, r); flow != nil {
			return &flow.Tags
		}
	case "env", "environment", "environments":
		if env := mock.findEnvironment(w, r); env != nil {
			return &env.Tags
		}
	case "control", "controls":
		if control := mock.findControl(w, r); control != nil {
			return &control.Tags
		}
	default:
		mockError(w, http.StatusNotImplemented, "Kosli fixture does not implement tags for "+r.PathValue("resource"))
	}
	return nil
}
