package digest

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/kosli-dev/cli/internal/logger"
)

// DirSha256 returns the sha256 fingerprint of a directory.
func DirSha256(dirPath string, excludePaths []string, logger *logger.Logger) (string, error) {
	logger.Debug("calculating fingerprint for path [%s] -- excluding paths: %s", dirPath, excludePaths)
	if err := validateDirectoryPath(dirPath); err != nil {
		return "", err
	}

	tmpDir, err := os.MkdirTemp("", "*")
	if err != nil {
		return "", err
	}
	defer func() {
		if err := os.RemoveAll(tmpDir); err != nil {
			logger.Warn("failed to remove temp dir %s: %v", tmpDir, err)
		}
	}()

	digestsFile, err := os.Create(filepath.Join(tmpDir, "digests"))
	if err != nil {
		return "", err
	}
	defer func() {
		if err := digestsFile.Close(); err != nil {
			// Log warning for cleanup error
			logger.Warn("failed to close digests file: %v", err)
		}
	}()

	exclusions, err := directoryExclusionsFor(dirPath, excludePaths, logger)
	if err != nil {
		return "", err
	}
	digest := directoryDigest{
		root:        dirPath,
		tmpDir:      tmpDir,
		digestsFile: digestsFile,
		exclusions:  exclusions,
		logger:      logger,
	}
	if err := filepath.WalkDir(dirPath, digest.walkEntry); err != nil {
		return "", err
	}
	return FileSha256(digestsFile.Name(), logger)
}

func validateDirectoryPath(dirPath string) error {
	info, err := os.Stat(dirPath)
	switch {
	case err != nil && dirPath == " ":
		return fmt.Errorf("%s. The directory path is '%s'. https://docs.kosli.com/faq/#pathimage-name-is-a-single-whitespace-character", err, dirPath)
	case err != nil:
		return err
	case !info.IsDir():
		return fmt.Errorf("%s is not a directory", dirPath)
	}
	return nil
}
