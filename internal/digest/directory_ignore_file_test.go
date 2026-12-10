package digest

import (
	"bufio"
	"path/filepath"
	"strings"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A stopped scan must not pass off the entries read so far as the file's rules.
func (suite *DigestTestSuite) TestExcludePathsFromFileErrorsOnAStoppedScan() {
	dir := suite.createDirWithFiles("stopped-scan", map[string]string{})
	path := filepath.Join(dir, ".kosli_ignore")
	suite.createFileWithContent(path, "#"+strings.Repeat("z", bufio.MaxScanTokenSize)+"\nlogs\n")

	paths, err := excludePathsFromFile(path)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), paths)
}

func (suite *DigestTestSuite) TestGetExcludePathsFromIgnoreFile() {
	const missingFileName = "NO_CREATE.ignore"
	for _, tc := range []struct {
		name           string
		ignoreFileName string
		content        string
		want           []string
	}{
		{
			name:           "missing file should return []",
			ignoreFileName: missingFileName,
			want:           []string{},
		},
		{
			name:           "empty file should return []",
			ignoreFileName: "empty.ignore",
			want:           []string{},
		},
		{
			name:           "a single line ignore file",
			ignoreFileName: "empty.ignore",
			content:        "logs",
			want:           []string{"logs"},
		},
		{
			name:           "a multi line ignore file",
			ignoreFileName: "multi.ignore",
			content:        "logs\n*/logs",
			want:           []string{"logs", "*/logs"},
		},
		{
			name:           "an ignore file with blank lines",
			ignoreFileName: "multi-with-blank.ignore",
			content:        "logs\n    \n\t\n*/logs\n",
			want:           []string{"logs", "*/logs"},
		},
		{
			name:           "a commented ignore file",
			ignoreFileName: "multi.ignore",
			content:        "logs\n# a line comment\n*/logs # an end of line comment",
			want:           []string{"logs", "*/logs"},
		},
	} {
		suite.Run(tc.name, func() {
			ignoreFilePath := filepath.Join(suite.tmpDir, tc.ignoreFileName)
			if tc.ignoreFileName != missingFileName {
				suite.createFileWithContent(ignoreFilePath, tc.content)
			}

			actual, err := excludePathsFromFile(ignoreFilePath)
			require.NoError(suite.T(), err)
			assert.Equal(suite.T(), tc.want, actual)
		})
	}
}
