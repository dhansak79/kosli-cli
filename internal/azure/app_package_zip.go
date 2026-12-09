package azure

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/kosli-dev/cli/internal/utils"
)

// unzip extracts a zip archive to a specified destination directory.
func unzip(zipFile, destDir string, logger *logger.Logger) error {
	r, err := zip.OpenReader(zipFile)
	if err != nil {
		return err
	}
	defer func() {
		if err := r.Close(); err != nil {
			// Log warning for cleanup error
			logger.Warn("failed to close zip reader: %v", err)
		}
	}()

	// Resolved path to the entry name that produced it, so a collision can name
	// both sides.
	extracted := make(map[string]string, len(r.File))

	for _, f := range r.File {
		// The entry name comes from the deployed package, which anyone able to
		// deploy the app controls, so it must not be able to leave destDir.
		filePath, err := utils.ContainedPath(destDir, f.Name)
		if errors.Is(err, utils.ErrNamesNoFile) && f.FileInfo().IsDir() {
			// A "./" entry names destDir itself; there is nothing to create.
			continue
		}
		if err != nil {
			// One app's error cancels the whole run and .kosli_ignore is only read
			// after extraction, so the remedy is a changed package or --exclude.
			return fmt.Errorf("zip entry %w; the package cannot be extracted safely, so no app in the environment is reported until this app is redeployed without that entry or left out with --exclude", err)
		}

		if err := extractZipEntry(f, filePath, extracted, logger); err != nil {
			return fmt.Errorf("zip entry [%s]: %w", f.Name, err)
		}
	}
	return nil
}

// extractZipEntry writes one entry to filePath, which the caller has already
// checked stays inside the destination directory, and records it in extracted.
func extractZipEntry(f *zip.File, filePath string, extracted map[string]string, logger *logger.Logger) error {
	isDir := f.FileInfo().IsDir()
	if err := checkZipEntryKind(filePath, isDir); err != nil {
		return err
	}
	if err := createZipEntryDirectory(filePath, isDir); err != nil {
		return err
	}
	if isDir {
		return nil
	}

	dest, err := openZipOutput(filePath, extracted)
	if err != nil {
		return err
	}
	extracted[filePath] = f.Name
	return copyZipEntry(f, dest, logger)
}

func checkZipEntryKind(filePath string, isDir bool) error {
	// Legal in a zip, impossible on disk: one name as both a file and a
	// directory. Checked up front so the message names this entry rather than
	// whichever filesystem call happens to fail, and fails the same way on
	// every platform.
	if existing, statErr := os.Lstat(filePath); statErr == nil && existing.IsDir() != isDir {
		if existing.IsDir() {
			return errors.New("was already extracted as a directory")
		}
		return errors.New("was already extracted as a file")
	}
	return nil
}

func createZipEntryDirectory(filePath string, isDir bool) error {
	dir := filePath
	if !isDir {
		dir = filepath.Dir(filePath)
	}
	err := os.MkdirAll(dir, 0o700)
	if errors.Is(err, syscall.ENOTDIR) {
		// A file "a" and an entry under "a/".
		return errors.New("one of its parent directories was already extracted as a file")
	}
	if err != nil {
		return err
	}
	return nil
}

func openZipOutput(filePath string, extracted map[string]string) (*os.File, error) {
	// The tree is deleted once fingerprinted and the fingerprint never reads a
	// mode, so a constant is safe: it keeps a zero-mode entry readable and
	// drops setuid, setgid and sticky, which os.OpenFile would honour.
	// Writing every entry through OpenFile, never os.Symlink, is what keeps a
	// symlink entry from becoming a real symlink. Name containment does not
	// survive one, since a later entry or the fingerprinter would follow it
	// out of the destination.
	// Legal in a zip, and containment collapses "x", "/x" and "./x" onto one
	// path, but overwriting would fingerprint the package without the first
	// entry. This fails the same way on every platform.
	if first, dup := extracted[filePath]; dup {
		return nil, fmt.Errorf("resolves to the same local path as entry [%s]", first)
	}
	destFile, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		// No recorded entry resolves here, so the filesystem itself equates two
		// names: case, or Unicode form, on macOS and Windows. Moving the
		// snapshot is the operator's only remedy.
		return nil, errors.New("collides with an earlier entry whose name this filesystem treats as the same, such as one differing only in case; run the snapshot on a case-sensitive filesystem")
	}
	return destFile, err
}

func copyZipEntry(f *zip.File, destFile *os.File, logger *logger.Logger) error {
	zipFile, err := f.Open()
	if err != nil {
		_ = closeZipOutput(destFile, logger)
		return err
	}

	_, copyErr := io.Copy(destFile, zipFile)
	closeErr := closeZipOutput(destFile, logger)
	if err := zipFile.Close(); err != nil {
		logger.Warn("failed to close zip file: %v", err)
	}

	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

// A write error can surface only at Close. A truncated entry would otherwise
// be fingerprinted as though it were complete.
func closeZipOutput(file *os.File, logger *logger.Logger) error {
	err := file.Close()
	if err != nil {
		logger.Warn("failed to close destination file %s: %v", file.Name(), err)
	}
	return err
}
