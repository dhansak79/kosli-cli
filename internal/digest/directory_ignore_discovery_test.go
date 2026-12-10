package digest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Pinned at the function because DirSha256 cannot reach it: WalkDir reads the same
// directory and surfaces a persistent failure itself.
func (suite *DigestTestSuite) TestIgnoreFilePathInTreeFailsClosedOnAnUnreadableDir() {
	dir := suite.createDirWithFiles("unreadable", map[string]string{".kosli_ignore": ".kosli_ignore"})
	// Write and search but not read: Lstat resolves while ReadDir fails.
	require.NoError(suite.T(), os.Chmod(dir, 0300))
	defer func() { _ = os.Chmod(dir, 0700) }()

	if _, err := os.ReadDir(dir); err == nil {
		suite.T().Skip("directory is readable regardless of mode, probably running as root")
	}

	path, err := ignoreFilePathInTree(dir)
	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), "", path)
}

func (suite *DigestTestSuite) TestIgnoreFilePathInTree() {
	for i, t := range []struct {
		name       string
		ignoreName string
	}{
		{name: "the usual lower-case name", ignoreName: ".kosli_ignore"},
		{name: "an upper-case name on a case-insensitive filesystem", ignoreName: ".KOSLI_IGNORE"},
		{name: "a mixed-case name on a case-insensitive filesystem", ignoreName: ".Kosli_Ignore"},
	} {
		suite.Run(t.name, func() {
			// The directory name must not embed ignoreName: on a case-insensitive
			// filesystem the three cases would collapse into one directory.
			dir := suite.createDirWithFiles(fmt.Sprintf("tree%d", i), map[string]string{"app.js": "app"})
			suite.createFileWithContent(filepath.Join(dir, t.ignoreName), "logs")

			if _, err := os.Stat(filepath.Join(dir, ".kosli_ignore")); err != nil {
				suite.T().Skipf("filesystem is case-sensitive, so %s is not the ignore file", t.ignoreName)
			}

			got, err := ignoreFilePathInTree(dir)
			require.NoError(suite.T(), err)
			assert.Equal(suite.T(), filepath.Join(dir, t.ignoreName), got)
		})
	}
}

// The only test that fails under a folded-first mutation.
func (suite *DigestTestSuite) TestIgnoreFilePathInTreeWithBothSpellings() {
	dir := suite.createDirWithFiles("both", map[string]string{"app.js": "app"})
	suite.createFileWithContent(filepath.Join(dir, ".KOSLI_IGNORE"), "")
	suite.createFileWithContent(filepath.Join(dir, ".kosli_ignore"), "logs")
	suite.requireCaseSensitiveDir(dir)

	got, err := ignoreFilePathInTree(dir)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), filepath.Join(dir, ".kosli_ignore"), got)
}

func (suite *DigestTestSuite) requireCaseSensitiveDir(dir string) {
	entries, err := os.ReadDir(dir)
	require.NoError(suite.T(), err)
	found := 0
	for _, entry := range entries {
		if strings.EqualFold(entry.Name(), ".kosli_ignore") {
			found++
		}
	}
	if found < 2 {
		suite.T().Skip("filesystem is case-insensitive, so the two spellings are one file")
	}
}

func (suite *DigestTestSuite) TestIgnoreFilePathInTreeIgnoresADirectory() {
	dir := suite.createDirWithFiles("dir-named-ignore", map[string]string{"app.js": "app"})
	require.NoError(suite.T(), os.Mkdir(filepath.Join(dir, ".kosli_ignore"), 0777))
	suite.createFileWithContent(filepath.Join(dir, ".kosli_ignore", "inside.txt"), "secret")

	path, err := ignoreFilePathInTree(dir)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), "", path)

	withDir, err := DirSha256(dir, []string{".kosli_ignore"}, logger.NewStandardLogger())
	require.NoError(suite.T(), err)
	withoutDir, err := DirSha256(
		suite.createDirWithFiles("no-dir-named-ignore", map[string]string{"app.js": "app"}),
		nil, logger.NewStandardLogger())
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), withoutDir, withDir)
}

// Without the resolved-directory guard this reaches excludePathsFromFile and
// aborts the fingerprint with EISDIR.
func (suite *DigestTestSuite) TestIgnoreFilePathInTreeIgnoresASymlinkToADirectory() {
	dir := suite.createDirWithFiles("symlink-named-ignore", map[string]string{"app.js": "app"})
	require.NoError(suite.T(), os.Mkdir(filepath.Join(dir, "realdir"), 0777))
	require.NoError(suite.T(), os.Symlink(filepath.Join(dir, "realdir"), filepath.Join(dir, ".kosli_ignore")))

	path, err := ignoreFilePathInTree(dir)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), "", path)

	_, err = DirSha256(dir, nil, logger.NewStandardLogger())
	require.NoError(suite.T(), err)
}

func (suite *DigestTestSuite) TestIgnoreFilePathInTreeWithoutIgnoreFile() {
	dir := suite.createDirWithFiles("no-ignore", map[string]string{"app.js": "app"})
	got, err := ignoreFilePathInTree(dir)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), "", got)
}
