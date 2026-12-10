package digest

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Differential rather than golden: what matters is that the two trees differ.
func (suite *DigestTestSuite) TestDirSha256IgnoreFileCannotHideItself() {
	baseline := map[string]string{
		"app/index.js":    "console.log(1)",
		"app/lib/util.js": "exports.x = 1",
	}
	for i, t := range []struct {
		name         string
		ignore       string
		excludePaths []string
		wantEqual    bool
	}{
		{
			name:   "a self-excluding ignore file cannot hide an added file",
			ignore: ".kosli_ignore\napp/backdoor.js",
		},
		{
			name:   "a glob matching the ignore file cannot hide it",
			ignore: "*ignore*\napp/backdoor.js",
		},
		{
			name:   "a dotted glob matching the ignore file cannot hide it",
			ignore: ".kosli*\napp/backdoor.js",
		},
		{
			// filepathx concatenates the pieces of a ** pattern, so this resolves to
			// "dir//.kosli_ignore", which the walk never emits.
			name:   "a ** glob matching the ignore file cannot hide it",
			ignore: "**/.kosli_ignore\napp/backdoor.js",
		},
		{
			// Bare ** excludes every path, so this differs from the baseline whether
			// or not the ignore file is protected. It documents; the three cases above
			// pin.
			name:   "a bare ** cannot hide the ignore file",
			ignore: "**\napp/backdoor.js",
		},
		{
			// The entries still come from the tree, so a file listed there is hidden.
			// Pinned as the migration path, not as a safety property.
			name:         "--exclude of the ignore file keeps applying the entries it lists",
			ignore:       "app/backdoor.js",
			excludePaths: []string{".kosli_ignore"},
			wantEqual:    true,
		},
	} {
		suite.Run(t.name, func() {
			approved := suite.createDirWithFiles(fmt.Sprintf("approved%d", i), baseline)
			deployed := suite.createDirWithFiles(fmt.Sprintf("deployed%d", i), baseline)
			suite.createFileWithContent(filepath.Join(deployed, "app/backdoor.js"), "BACKDOOR")
			suite.createFileWithContent(filepath.Join(deployed, ".kosli_ignore"), t.ignore)

			approvedSha, err := DirSha256(approved, t.excludePaths, logger.NewStandardLogger())
			require.NoError(suite.T(), err)
			deployedSha, err := DirSha256(deployed, t.excludePaths, logger.NewStandardLogger())
			require.NoError(suite.T(), err)

			if t.wantEqual {
				assert.Equal(suite.T(), approvedSha, deployedSha)
			} else {
				assert.NotEqual(suite.T(), approvedSha, deployedSha,
					"the added file is invisible to the fingerprint")
			}
		})
	}
}

func (suite *DigestTestSuite) TestDirSha256LogsWhenTheIgnoreFileIsKept() {
	dir := suite.createDirWithFiles("kept", map[string]string{"app/index.js": "console.log(1)"})
	suite.createFileWithContent(filepath.Join(dir, ".kosli_ignore"), ".kosli_ignore")

	var out bytes.Buffer
	_, err := DirSha256(dir, nil, logger.NewLogger(io.Discard, &out, true))
	require.NoError(suite.T(), err)

	assert.Contains(suite.T(), out.String(), "an exclusion list cannot exclude itself")
}

// The silent legs carry this test: the warning must speak only when the exclusion
// reaches the walk.
func (suite *DigestTestSuite) TestDirSha256WarnsOnlyWhenAFlagExclusionWeakensTheFingerprint() {
	const warning = "is excluded by a flag"
	for i, t := range []struct {
		name         string
		ignore       string
		excludePaths []string
		wantWarning  bool
	}{
		{
			name:         "excluding an ignore file that carries rules",
			ignore:       "logs",
			excludePaths: []string{".kosli_ignore"},
			wantWarning:  true,
		},
		{
			name:         "excluding an empty ignore file still weakens the fingerprint",
			ignore:       "",
			excludePaths: []string{".kosli_ignore"},
			wantWarning:  true,
		},
		{
			name:         "excluding a comment-only ignore file still weakens the fingerprint",
			ignore:       "# nothing to see here",
			excludePaths: []string{".kosli_ignore"},
			wantWarning:  true,
		},
		{
			// Silent because nothing is excluded at all: filepathx resolves this to
			// "dir//.kosli_ignore", which the walk never emits. Give ** patterns a
			// path the walk emits and this case moves to wantWarning: true.
			name:         "a ** spelling that never excludes anything stays silent",
			ignore:       "logs",
			excludePaths: []string{"**/.kosli_ignore"},
			wantWarning:  false,
		},
		{
			name:   "no flag exclusion at all",
			ignore: "logs",
		},
		{
			name:         "excluding an unrelated path",
			ignore:       "logs",
			excludePaths: []string{"app"},
		},
	} {
		suite.Run(t.name, func() {
			dir := suite.createDirWithFiles(fmt.Sprintf("warn%d", i), map[string]string{
				"app/index.js": "console.log(1)",
				"logs/a.log":   "noise",
			})
			suite.createFileWithContent(filepath.Join(dir, ".kosli_ignore"), t.ignore)

			var warnings bytes.Buffer
			_, err := DirSha256(dir, t.excludePaths, logger.NewLogger(io.Discard, &warnings, false))
			require.NoError(suite.T(), err)

			if t.wantWarning {
				assert.Contains(suite.T(), warnings.String(), warning)
			} else {
				assert.NotContains(suite.T(), warnings.String(), warning)
			}
		})
	}
}

// Documents rather than pins: a folded-first mutation locates the empty decoy, so
// no rules are read and the trees differ regardless.
func (suite *DigestTestSuite) TestDirSha256IgnoreFileCannotHideItselfBesideACaseVariant() {
	baseline := map[string]string{"app/index.js": "console.log(1)"}
	approved := suite.createDirWithFiles("approved-decoy", baseline)
	suite.createFileWithContent(filepath.Join(approved, ".KOSLI_IGNORE"), "")
	suite.createFileWithContent(filepath.Join(approved, ".kosli_ignore"), ".kosli_ignore")
	suite.requireCaseSensitiveDir(approved)

	deployed := suite.createDirWithFiles("deployed-decoy", baseline)
	suite.createFileWithContent(filepath.Join(deployed, ".KOSLI_IGNORE"), "")
	suite.createFileWithContent(filepath.Join(deployed, ".kosli_ignore"), ".kosli_ignore\napp/backdoor.js")
	suite.createFileWithContent(filepath.Join(deployed, "app/backdoor.js"), "BACKDOOR")

	approvedSha, err := DirSha256(approved, nil, logger.NewStandardLogger())
	require.NoError(suite.T(), err)
	deployedSha, err := DirSha256(deployed, nil, logger.NewStandardLogger())
	require.NoError(suite.T(), err)

	assert.NotEqual(suite.T(), approvedSha, deployedSha,
		"the added file is invisible to the fingerprint")
}

// An alias is a distinct walk entry, so excluding it leaves the ignore file in the
// digest.
func (suite *DigestTestSuite) TestDirSha256IgnoreFileAliasesStayExcludable() {
	baseline := map[string]string{"app/index.js": "console.log(1)"}
	for i, t := range []struct {
		name string
		link func(ignorePath, aliasPath string) error
	}{
		{name: "a hard link of the ignore file can be excluded", link: os.Link},
		{
			name: "a symlink to the ignore file can be excluded",
			link: func(ignorePath, aliasPath string) error { return os.Symlink(ignorePath, aliasPath) },
		},
	} {
		suite.Run(t.name, func() {
			withAlias := suite.createDirWithFiles(fmt.Sprintf("with-alias%d", i), baseline)
			suite.createFileWithContent(filepath.Join(withAlias, ".kosli_ignore"), "alias")
			require.NoError(suite.T(), t.link(
				filepath.Join(withAlias, ".kosli_ignore"),
				filepath.Join(withAlias, "alias"),
			))

			noAlias := suite.createDirWithFiles(fmt.Sprintf("no-alias%d", i), baseline)
			suite.createFileWithContent(filepath.Join(noAlias, ".kosli_ignore"), "alias")

			withAliasSha, err := DirSha256(withAlias, nil, logger.NewStandardLogger())
			require.NoError(suite.T(), err)
			noAliasSha, err := DirSha256(noAlias, nil, logger.NewStandardLogger())
			require.NoError(suite.T(), err)

			assert.Equal(suite.T(), noAliasSha, withAliasSha,
				"the alias is excluded, leaving the same digest as a tree without it")
		})
	}
}

// Only the root ignore file is read as an exclusion list.
func (suite *DigestTestSuite) TestDirSha256NestedIgnoreFileIsExcludable() {
	baseline := map[string]string{
		"app.js":          "app",
		"vendor/lib/v.js": "v",
		".kosli_ignore":   "vendor/**/.kosli_ignore",
	}
	withNested := suite.createDirWithFiles("with-nested", baseline)
	suite.createFileWithContent(filepath.Join(withNested, "vendor/lib/.kosli_ignore"), "nested-rules")
	withoutNested := suite.createDirWithFiles("without-nested", baseline)

	withNestedSha, err := DirSha256(withNested, nil, logger.NewStandardLogger())
	require.NoError(suite.T(), err)
	withoutNestedSha, err := DirSha256(withoutNested, nil, logger.NewStandardLogger())
	require.NoError(suite.T(), err)

	assert.Equal(suite.T(), withoutNestedSha, withNestedSha,
		"a nested .kosli_ignore is an ordinary file and the root list may exclude it")
}

// A case-insensitive filesystem lets the ignore file be named in one case and refer
// to itself in another.
func (suite *DigestTestSuite) TestDirSha256IgnoreFileCannotHideItselfCaseInsensitiveFS() {
	for i, t := range []struct {
		name       string
		ignoreName string
		ignore     string
	}{
		{
			name:       "an upper-case ignore file naming itself cannot hide an added file",
			ignoreName: ".KOSLI_IGNORE",
			ignore:     ".KOSLI_IGNORE\napp/backdoor.js",
		},
		{
			name:       "a mixed-case ignore file naming itself cannot hide an added file",
			ignoreName: ".Kosli_Ignore",
			ignore:     ".Kosli_Ignore\napp/backdoor.js",
		},
		{
			name:       "an upper-case glob cannot hide an upper-case ignore file",
			ignoreName: ".KOSLI_IGNORE",
			ignore:     ".KOSLI*\napp/backdoor.js",
		},
	} {
		suite.Run(t.name, func() {
			baseline := map[string]string{
				"app/index.js":    "console.log(1)",
				"app/lib/util.js": "exports.x = 1",
			}
			approved := suite.createDirWithFiles(fmt.Sprintf("approved%d", i), baseline)
			deployed := suite.createDirWithFiles(fmt.Sprintf("deployed%d", i), baseline)
			suite.createFileWithContent(filepath.Join(deployed, "app/backdoor.js"), "BACKDOOR")
			suite.createFileWithContent(filepath.Join(deployed, t.ignoreName), t.ignore)

			if _, err := os.Stat(filepath.Join(deployed, ".kosli_ignore")); err != nil {
				suite.T().Skipf("filesystem is case-sensitive, so %s is not read as an ignore file", t.ignoreName)
			}

			approvedSha, err := DirSha256(approved, nil, logger.NewStandardLogger())
			require.NoError(suite.T(), err)
			deployedSha, err := DirSha256(deployed, nil, logger.NewStandardLogger())
			require.NoError(suite.T(), err)

			assert.NotEqual(suite.T(), approvedSha, deployedSha,
				"the added file is invisible to the fingerprint")
		})
	}
}
