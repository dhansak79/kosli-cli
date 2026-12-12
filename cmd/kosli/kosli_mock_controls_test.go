package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

const mockControlIDPattern = `^[a-zA-Z0-9\-._~]+$`

var mockControlID = regexp.MustCompile(mockControlIDPattern)

type mockControl struct {
	ID          string            `json:"identifier"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Links       map[string]string `json:"links,omitempty"`
	Tags        map[string]string `json:"tags"`
	Archived    bool              `json:"archived"`
	Version     int               `json:"version"`
}

func (mock *kosliMock) registerControls(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v2/controls/{org}", mock.createControl)
	mux.HandleFunc("GET /api/v2/controls/{org}", mock.listControls)
	mux.HandleFunc("GET /api/v2/controls/{org}/{name}", mock.getControl)
	mux.HandleFunc("PUT /api/v2/controls/{org}/{name}", mock.updateControl)
	mux.HandleFunc("POST /api/v2/controls/{org}/{name}/archive", mock.setControlArchived(true))
	mux.HandleFunc("POST /api/v2/controls/{org}/{name}/unarchive", mock.setControlArchived(false))
}

func (mock *kosliMock) createControl(w http.ResponseWriter, r *http.Request) {
	var control mockControl
	if err := json.NewDecoder(r.Body).Decode(&control); err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if !mockControlID.MatchString(control.ID) {
		mockInvalidName(w, "identifier", control.ID, mockControlIDPattern)
		return
	}
	if control.Name == "" {
		mockError(w, http.StatusUnprocessableEntity, "Control name is required")
		return
	}
	key := mockResourceKey{org: r.PathValue("org"), name: control.ID}
	if mock.controls[key] != nil {
		mockError(w, http.StatusConflict, fmt.Sprintf("A control with identifier '%s' already exists in organization '%s'", key.name, key.org))
		return
	}
	control.Version = 1
	mock.controls[key] = &control
	mockJSON(w, http.StatusCreated, control)
}

func (mock *kosliMock) findControl(w http.ResponseWriter, r *http.Request) *mockControl {
	key := mockKey(r)
	control := mock.controls[key]
	if control == nil {
		mockError(w, http.StatusNotFound, fmt.Sprintf("Control '%s' does not exist in org '%s'", key.name, key.org))
	}
	return control
}

func (mock *kosliMock) getControl(w http.ResponseWriter, r *http.Request) {
	if control := mock.findControl(w, r); control != nil {
		mockJSON(w, http.StatusOK, control)
	}
}

func (mock *kosliMock) updateControl(w http.ResponseWriter, r *http.Request) {
	control := mock.findControl(w, r)
	if control == nil {
		return
	}
	updated := *control
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	updated.Version++
	*control = updated
	mockJSON(w, http.StatusOK, control)
}

func (mock *kosliMock) setControlArchived(archived bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if control := mock.findControl(w, r); control != nil {
			control.Archived = archived
			mockJSON(w, http.StatusOK, control)
		}
	}
}

func (mock *kosliMock) listControls(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	controls := make([]*mockControl, 0)
	for key, control := range mock.controls {
		if key.org == r.PathValue("org") && control.matches(query) {
			controls = append(controls, control)
		}
	}
	mockSort(controls, func(control *mockControl) string { return control.ID }, query.Get("sort_direction"))
	mockNamedPage(w, r, "controls", controls)
}

func (control *mockControl) matches(query url.Values) bool {
	archived := query.Get("archived") == "true"
	search := strings.ToLower(query.Get("search"))
	return control.Archived == archived &&
		(mockSearchMatches(control.ID, search, true) || mockSearchMatches(control.Name, search, true)) &&
		mockMatchesTags(control.Tags, query["tag"])
}
