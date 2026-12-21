package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func goldenPath(filename string) string {
	if filepath.IsAbs(filename) {
		return filename
	}
	return filepath.Join("testdata", filename)
}

func compareTwoFiles(actualFilename, expectedFilename string) error {
	actual, err := os.ReadFile(actualFilename)
	if err != nil {
		return fmt.Errorf("unable to read golden file %s: %w", actualFilename, err)
	}

	expected, err := os.ReadFile(expectedFilename)
	if err != nil {
		return fmt.Errorf("unable to read golden file %s: %w", expectedFilename, err)
	}
	return compareFileBytes(actual, expected)
}

// compareAgainstFile compares the content of an actual file against a file containing regex patterns.
func compareAgainstFile(actual []byte, filename string) error {
	// Read the expected file with regex patterns
	expectedFile, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("unable to read golden file %s: %w", filename, err)
	}
	defer func() {
		if err := expectedFile.Close(); err != nil {
			// Log warning but don't fail the test for cleanup errors
			logger.Warn("failed to close file %s: %v", filename, err)
		}
	}()

	return compareGoldenLines(expectedFile, actual)
}

func compareGoldenLines(expected *os.File, actual []byte) error {
	expectedScanner := bufio.NewScanner(expected)
	actualScanner := bufio.NewScanner(bytes.NewReader(actual))

	lineNum := 1
	for expectedScanner.Scan() {
		if !actualScanner.Scan() {
			if err := actualScanner.Err(); err != nil {
				return fmt.Errorf("error reading actual content: %w", err)
			}
			return fmt.Errorf("line %d: expected more lines in actual content", lineNum)
		}

		expectedLine := strings.TrimSpace(expectedScanner.Text())
		actualLine := strings.TrimSpace(actualScanner.Text())
		pattern, err := regexp.Compile(expectedLine + "$")
		if err != nil {
			return fmt.Errorf("invalid regex on line %d in golden file %s: %w", lineNum, expected.Name(), err)
		}
		if !pattern.MatchString(actualLine) {
			return fmt.Errorf("line %d does not match: expected pattern '%s', got '%s'", lineNum, expectedLine, actualLine)
		}

		lineNum++
	}

	if err := expectedScanner.Err(); err != nil {
		return fmt.Errorf("error reading golden file %s: %w", expected.Name(), err)
	}

	return checkRemainingActual(actualScanner, lineNum)
}

func checkRemainingActual(actualScanner *bufio.Scanner, lineNum int) error {
	// Check if there are extra lines in the actual content
	if actualScanner.Scan() {
		return fmt.Errorf("unexpected additional content after line %d in actual content", lineNum)
	}

	if err := actualScanner.Err(); err != nil {
		return fmt.Errorf("error reading actual content: %w", err)
	}

	return nil
}

func compareFileBytes(actual, expected []byte) error {
	actual = normalize(actual)
	expected = normalize(expected)

	if !bytes.Equal(actual, expected) {
		return errors.New("actual does not match expected")
	}
	return nil
}

func normalize(in []byte) []byte {
	normalized := bytes.ReplaceAll(in, []byte("\r\n"), []byte("\n"))
	return []byte(strings.TrimSpace(string(normalized)))
}

func TestGoldenRegexFile(t *testing.T) {
	tests := []struct {
		name     string
		patterns string
		actual   string
		wantErr  string
	}{
		{name: "matches lines and trims whitespace", patterns: " item [0-9]+ \n done \n", actual: " item 27\r\n done \r\n"},
		{name: "requires the end of the line", patterns: "item [0-9]+\n", actual: "item 27 more\n", wantErr: "line 1 does not match"},
		{name: "requires every line", patterns: "item\ndone\n", actual: "item\n", wantErr: "line 2: expected more lines"},
		{name: "rejects extra lines", patterns: "item\n", actual: "item\ndone\n", wantErr: "unexpected additional content"},
		{name: "reports oversized actual line", patterns: "one\ntwo\n", actual: "one\n" + strings.Repeat("x", bufio.MaxScanTokenSize+1), wantErr: "error reading actual content"},
		{name: "reports oversized expected line", patterns: "one\n" + strings.Repeat("x", bufio.MaxScanTokenSize+1), actual: "one\ntwo\n", wantErr: "error reading golden file"},
		{name: "reports invalid patterns", patterns: "item\n[\n", actual: "item\ndone\n", wantErr: "invalid regex on line 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "expected.txt")
			require.NoError(t, os.WriteFile(filename, []byte(tt.patterns), 0600))

			err := compareAgainstFile([]byte(tt.actual), filename)
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}
