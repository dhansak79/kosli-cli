package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSonarReportTask(t *testing.T) {
	const report = "ceTaskUrl=https://example.invalid/api/ce/task?id=previous\n" +
		"dashboardUrl=https://example.invalid/dashboard?id=sample&pullRequest=42\n" +
		"ceTaskUrl=https://example.invalid/api/ce/task?id=current\n" +
		"ceTaskUrl\n" +
		"dashboardUrl=https://example.invalid/dashboard?id=sample\n"
	path := filepath.Join(t.TempDir(), sonarReportTaskName)
	require.NoError(t, os.WriteFile(path, []byte(report), 0600))

	require.Equal(t, reportTaskData{
		ceTaskURL: "https://example.invalid/api/ce/task?id=current",
		prKey:     "42",
	}, parseReportTask(t, path))
}

func TestExtractSonarReportTaskSelectsRootFile(t *testing.T) {
	const report = "ceTaskUrl=https://example.invalid/api/ce/task?id=current\n"
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	nested, err := archive.Create("other/" + sonarReportTaskName)
	require.NoError(t, err)
	_, err = fmt.Fprint(nested, "a different report")
	require.NoError(t, err)
	root, err := archive.Create(sonarReportTaskName)
	require.NoError(t, err)
	_, err = fmt.Fprint(root, report)
	require.NoError(t, err)
	require.NoError(t, archive.Close())
	path := filepath.Join(t.TempDir(), "artifact.zip")
	require.NoError(t, os.WriteFile(path, content.Bytes(), 0600))
	destination := t.TempDir()

	require.NoError(t, extractSonarReportTask(path, destination))
	got, err := os.ReadFile(filepath.Join(destination, sonarReportTaskName))
	require.NoError(t, err)
	require.Equal(t, report, string(got))
}

func TestSonarFixtureClientReadsAuthorizedJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/scan", r.URL.Path)
		assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, err := fmt.Fprint(w, `{"revision":"sample-revision"}`)
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)
	client := sonarFixtureClient{token: "test-token"}
	var scan struct {
		Revision string `json:"revision"`
	}

	client.getJSON(t, server.URL+"/scan", &scan)

	require.Equal(t, "sample-revision", scan.Revision)
}
