package digest

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

func TestDirSha256WithFileAndFlagExclusions(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "a"), 0o700))
	for path, content := range map[string]string{
		IgnoreFileName: "*.tmp\n",
		"a/item":       "some data\n",
		"readme.txt":   "sample\n",
		"cache.tmp":    "ignored by rule\n",
		"scratch.log":  "ignored by flag\n",
	} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, filepath.FromSlash(path)), []byte(content), 0o600))
	}

	got, err := DirSha256(dir, []string{"scratch.log"}, logger.NewLogger(io.Discard, io.Discard, false))
	require.NoError(t, err)
	// The name and content digests are appended in walk order for .kosli_ignore,
	// a, a/item and readme.txt. The root name and the two excluded files are absent.
	require.Equal(t, "35d13497ec3e0d6571a68cb788e0aa323a5767837f832853b9aa4134815669ba", got)
}

func TestDirSha256ReportsInvalidExclusionPatterns(t *testing.T) {
	log := logger.NewLogger(io.Discard, io.Discard, false)
	t.Run("flag", func(t *testing.T) {
		got, err := DirSha256(t.TempDir(), []string{"["}, log)
		require.ErrorIs(t, err, filepath.ErrBadPattern)
		require.Empty(t, got)
	})
	t.Run("ignore file", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, IgnoreFileName), []byte("[\n"), 0o600))
		got, err := DirSha256(dir, nil, log)
		require.ErrorIs(t, err, filepath.ErrBadPattern)
		require.Empty(t, got)
	})
}

func TestDirSha256ReportsUnavailableTempDirectory(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(t.TempDir(), "missing")
	t.Setenv("TMPDIR", missing)
	t.Setenv("TMP", missing)
	t.Setenv("TEMP", missing)

	got, err := DirSha256(dir, nil, logger.NewLogger(io.Discard, io.Discard, false))
	require.ErrorIs(t, err, os.ErrNotExist)
	require.Empty(t, got)
}

func TestFilesystemDigestReportsSingleSpacePath(t *testing.T) {
	t.Chdir(t.TempDir())
	log := logger.NewLogger(io.Discard, io.Discard, false)
	_, err := DirSha256(" ", nil, log)
	require.ErrorContains(t, err, "The directory path is ' '")
	_, err = FileSha256(" ", log)
	require.ErrorContains(t, err, "The filename is ' '")
}

func TestFileSha256ReportsUnreadableContent(t *testing.T) {
	got, err := FileSha256(t.TempDir(), logger.NewLogger(io.Discard, io.Discard, false))
	require.Error(t, err)
	require.Empty(t, got)
}
