package sonar_test

import (
	"net/http/httptest"
	"testing"
)

func TestGetSonarResults_ReportTaskTakesPrecedenceOverExplicitTaskURL(t *testing.T) {
	fake := &fakeSonarCloudCETask{currentTaskID: shortTaskID}
	server := httptest.NewServer(fake.handler())
	t.Cleanup(server.Close)

	config := newCETaskConfig(t, server.URL, true)
	config.CETaskURL = server.URL + "/other-ce-task"

	results, err := config.GetSonarResults(discardLogger())
	if err != nil {
		t.Fatalf("attest scan from report-task.txt: %v", err)
	}
	if results.TaskID != shortTaskID || results.Revision != shortLatestCommit {
		t.Fatalf("expected task %q and revision %q, got %q and %q", shortTaskID, shortLatestCommit, results.TaskID, results.Revision)
	}
}
