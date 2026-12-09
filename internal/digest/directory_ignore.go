package digest

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// IgnoreFileName is the exclusion list a directory artifact may carry at its root.
const IgnoreFileName = ".kosli_ignore"

// ignoreFilePathInTree returns the tree's ignore file as filepath.WalkDir emits
// it, or "" when there is none.
//
// The name comes from the directory listing because a case-insensitive filesystem
// stores one spelling and opens any of them. Snapshotting S3 or Azure unzips the
// tree onto the machine running the CLI, so that filesystem is the operator's.
//
// An exact match wins over a folded one so that IgnoreFileName owns the rules
// where a case-sensitive filesystem holds both spellings as distinct files.

func ignoreFilePathInTree(dirPath string) (string, error) {
	// "" is also the answer for a tree with no ignore file, so a swallowed error
	// would silently mean "no exclusions".
	_, err := os.Lstat(filepath.Join(dirPath, IgnoreFileName))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", nil
	case err != nil:
		return "", err
	}

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return "", err
	}
	folded := ""
	for _, entry := range entries {
		path := ignoreFileCandidate(dirPath, entry)
		switch {
		case path == "":
			continue
		case entry.Name() == IgnoreFileName:
			return path, nil
		case folded == "":
			folded = path
		}
	}
	return folded, nil
}

func ignoreFileCandidate(dirPath string, entry fs.DirEntry) string {
	if !strings.EqualFold(entry.Name(), IgnoreFileName) || entry.IsDir() {
		return ""
	}
	path := filepath.Join(dirPath, entry.Name())
	// The dirent type alone can't identify symlinks to directories. Following
	// them lets us skip those entries just like directories of the same name.
	if resolved, err := os.Stat(path); err == nil && resolved.IsDir() {
		return ""
	}
	return path
}

func excludePathsFromFile(path string) ([]string, error) {
	file, err := os.Open(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return []string{}, nil
	case err != nil:
		return nil, err
	}
	defer func() {
		if err := file.Close(); err != nil {
			// Log warning for cleanup error
			fmt.Printf("warning: failed to close file %s: %v\n", path, err)
		}
	}()
	excludes, err := ParseIgnoreRules(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", path, err)
	}
	return excludes, nil
}

// ParseIgnoreRules reads the content of a .kosli_ignore file: one path or glob
// per line, with "#" starting a comment and blank lines skipped. It is the same
// reading DirSha256 gives the file, for callers that hold the bytes rather than
// a path.
func ParseIgnoreRules(r io.Reader) ([]string, error) {
	var rules = []string{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line, _, _ := strings.Cut(scanner.Text(), "#")
		line = strings.TrimSpace(line)
		if len(line) > 0 {
			rules = append(rules, line)
		}
	}
	// A stopped scan yields the entries read so far, so an unchecked error means
	// fingerprinting against a rule set the file does not hold.
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return rules, nil
}
