package main

import (
	"archive/zip"
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const sonarReportTaskName = "report-task.txt"

func extractSonarReportTask(path, dir string) error {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("open artifact zip: %w", err)
	}
	defer func() { _ = archive.Close() }()

	for _, file := range archive.File {
		if file.Name == sonarReportTaskName {
			return writeSonarReportTask(file, dir)
		}
	}
	return fmt.Errorf("%s not found in artifact zip", sonarReportTaskName)
}

func writeSonarReportTask(file *zip.File, dir string) error {
	body, err := file.Open()
	if err != nil {
		return fmt.Errorf("open %s in artifact zip: %w", sonarReportTaskName, err)
	}
	defer func() { _ = body.Close() }()
	return writeSonarFixtureFile(filepath.Join(dir, sonarReportTaskName), body)
}

func writeSonarFixtureFile(path string, content io.Reader) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", filepath.Base(path), err)
	}
	defer func() { _ = file.Close() }()
	if _, err := io.Copy(file, content); err != nil {
		return fmt.Errorf("write %s: %w", filepath.Base(path), err)
	}
	return nil
}

type reportTaskData struct {
	ceTaskURL string
	prKey     string
}

func parseReportTask(t *testing.T, path string) reportTaskData {
	t.Helper()
	file, err := os.Open(path)
	require.NoErrorf(t, err, "open report task %s", path)
	defer func() { _ = file.Close() }()

	var data reportTaskData
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		data.readLine(scanner.Text())
	}
	return data
}

func (data *reportTaskData) readLine(line string) {
	key, value, found := strings.Cut(line, "=")
	if !found {
		return
	}
	switch key {
	case "ceTaskUrl":
		data.ceTaskURL = value
	case "dashboardUrl":
		_, prKey, found := strings.Cut(value, "pullRequest=")
		if found {
			data.prKey = prKey
		}
	}
}
