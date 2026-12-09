package digest

import (
	"path/filepath"
	"slices"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/yargevad/filepathx"
)

type directoryExclusions struct {
	paths         []string
	protectedPath string
}

type directoryIgnoreFile struct {
	root string
	path string
}

type exclusionPatterns []string

func directoryExclusionsFor(dirPath string, flagPatterns exclusionPatterns, log *logger.Logger) (directoryExclusions, error) {
	ignorePath, err := ignoreFilePathInTree(dirPath)
	if err != nil {
		return directoryExclusions{}, err
	}
	ignore := directoryIgnoreFile{root: dirPath, path: ignorePath}

	flagPaths, err := flagPatterns.expand(dirPath)
	if err != nil {
		return directoryExclusions{}, err
	}
	protectedPath := ignore.protectedPath(flagPaths, log)

	ignoredPaths, err := ignore.excludedPaths(log)
	if err != nil {
		return directoryExclusions{}, err
	}
	return directoryExclusions{paths: append(flagPaths, ignoredPaths...), protectedPath: protectedPath}, nil
}

// protectedPath keeps the exclusion list in the fingerprint even if a rule
// matches it. Explicit flag exclusions still win and warn about the effect.
func (ignore directoryIgnoreFile) protectedPath(flagPaths []string, log *logger.Logger) string {
	if ignore.path == "" || !slices.Contains(flagPaths, ignore.path) {
		return ignore.path
	}
	// A flag exclusion drops the list's content from the digest, so the tree may
	// supply any content on a later run whatever it holds now.
	log.Warn("%s is excluded by a flag, so its rules are applied while its content is not fingerprinted: "+
		"the directory can change the list at any time, and files it comes to list stay invisible. "+
		"Move the entries to --exclude and delete the file to get the same fingerprint without that.", ignore.path)
	return ""
}

func (ignore directoryIgnoreFile) excludedPaths(log *logger.Logger) ([]string, error) {
	if ignore.path == "" {
		return nil, nil
	}
	// Reading the located path makes the file protected, the file read and the file
	// hashed one string. The rules are read before the file is hashed, so a tree that
	// rewrites it in between has these rules applied to different content.
	rules, err := excludePathsFromFile(ignore.path)
	if err != nil {
		return nil, err
	}
	if len(rules) > 0 {
		log.Debug("  -> ignore file used %s -- excluding paths: %s", ignore.path, rules)
	}
	return exclusionPatterns(rules).expand(ignore.root)
}

// expand resolves patterns relative to dirPath into the paths they match.
func (patterns exclusionPatterns) expand(dirPath string) ([]string, error) {
	paths := []string{}
	for _, pattern := range patterns {
		found, err := filepathx.Glob(filepath.Join(dirPath, pattern))
		if err != nil {
			return nil, err
		}
		paths = append(paths, found...)
	}
	return paths, nil
}
