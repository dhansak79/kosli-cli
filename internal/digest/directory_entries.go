package digest

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/kosli-dev/cli/internal/utils"
)

type directoryDigest struct {
	root        string
	tmpDir      string
	digestsFile *os.File
	exclusions  directoryExclusions
	logger      *logger.Logger
}

type directoryEntry struct {
	path string
	info fs.DirEntry
}

func (d directoryDigest) walkEntry(path string, entry fs.DirEntry, walkErr error) error {
	if walkErr != nil {
		return walkErr
	}
	// Leaving out the root name keeps the fingerprint stable if the root is renamed.
	if path == d.root {
		return nil
	}
	child := directoryEntry{path: path, info: entry}
	if d.excluded(child) {
		return d.skipEntry(child)
	}

	info, err := child.stat()
	if err != nil {
		return err
	}
	nameDigest, err := d.addNameDigest(entry.Name())
	if err != nil {
		return err
	}
	if info.IsDir() {
		return d.addDirectoryEntry(child, nameDigest)
	}
	return d.addFileContent(child, nameDigest)
}

func (entry directoryEntry) stat() (fs.FileInfo, error) {
	if entry.info.Type()&os.ModeSymlink != 0 {
		return os.Stat(entry.path)
	}
	return entry.info.Info()
}

func (d directoryDigest) excluded(entry directoryEntry) bool {
	if !slices.Contains(d.exclusions.paths, entry.path) {
		return false
	}
	if entry.path != d.exclusions.protectedPath {
		return true
	}
	d.logger.Debug("keeping %s although an exclusion matches it: an exclusion list cannot exclude itself. "+
		"Move its entries to --exclude and delete the file to recover the previous fingerprint.", entry.path)
	return false
}

func (d directoryDigest) skipEntry(entry directoryEntry) error {
	if entry.info.IsDir() {
		d.logger.Debug("skipping dir %s (and its contents) as it matches excluded paths", entry.path)
		return fs.SkipDir
	}
	d.logger.Debug("skipping %s as it matches excluded paths", entry.path)
	return nil
}

func (d directoryDigest) addDirectoryEntry(entry directoryEntry, nameDigest string) error {
	if entry.info.Type()&os.ModeSymlink == 0 {
		d.logger.Debug("dir path: %s -- dirname digest: %v", entry.path, nameDigest)
		return nil
	}
	d.logger.Debug("symlink path: %s -- linkname digest: %v", entry.path, nameDigest)

	targetPath, err := os.Readlink(entry.path)
	if err != nil {
		return err
	}
	// A directory symlink contributes the link target text as well as its name.
	targetDigest, err := d.addNameDigest(targetPath)
	if err != nil {
		return err
	}
	d.logger.Debug("symlink: %s (points to %s) -- digest: %v", entry.path, targetPath, targetDigest)
	return nil
}

func (d directoryDigest) addFileContent(entry directoryEntry, nameDigest string) error {
	d.logger.Debug("file path: %s -- filename digest: %s", entry.path, nameDigest)
	contentDigest, err := FileSha256(entry.path, d.logger)
	if err != nil {
		return err
	}
	d.logger.Debug("filename: %s -- content digest: %s", entry.path, contentDigest)
	_, err = d.digestsFile.Write([]byte(contentDigest))
	return err
}

// addNameDigest appends the hex digest of an entry name or symlink target.
func (d directoryDigest) addNameDigest(name string) (string, error) {
	nameFilePath := filepath.Join(d.tmpDir, "name")
	if err := utils.CreateFileWithContent(nameFilePath, name); err != nil {
		return "", err
	}
	nameDigest, err := FileSha256(nameFilePath, d.logger)
	if err != nil {
		return "", err
	}
	if _, err := d.digestsFile.Write([]byte(nameDigest)); err != nil {
		return "", err
	}
	return nameDigest, nil
}
