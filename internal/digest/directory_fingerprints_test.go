package digest

import (
	"os"
	"path/filepath"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fileEntry struct {
	name    string
	content string
}

type dirEntry struct {
	name  string
	files []fileEntry
	dirs  []dirEntry
}

type directoryDigestCase struct {
	name         string
	dirName      string
	files        []fileEntry
	dirs         []dirEntry
	excludePaths []string
	want         string
}

func (suite *DigestTestSuite) TestDirSha256() {
	for _, tc := range append(directoryDigestCases(), directoryExclusionCases()...) {
		suite.Run(tc.name, func() {
			topLevelPath := filepath.Join(suite.tmpDir, tc.dirName)
			err := os.Mkdir(topLevelPath, 0777)
			require.NoErrorf(suite.T(), err, "error creating test dir %s", tc.dirName)
			suite.createNestedDir(topLevelPath, tc.files, tc.dirs)

			sha256, err := DirSha256(topLevelPath, tc.excludePaths, logger.NewStandardLogger())
			require.NoErrorf(suite.T(), err, "error creating digest for test dir %s", topLevelPath)
			assert.Equal(suite.T(), tc.want, sha256)
		})
	}
}

func directoryDigestCases() []directoryDigestCase {
	const expandedContent = "some content. And some more."
	sampleYAML := []fileEntry{{name: "sample.yaml", content: expandedContent}}
	nestedFiles := []fileEntry{
		{name: "file1", content: "content1"},
		{name: "file2", content: "content2"},
	}
	return []directoryDigestCase{
		{
			name:    "change client (python) counterpart.",
			dirName: "test_dir_with_one_file_with_known_content",
			files:   []fileEntry{{name: "file.extra", content: "this is known extra content"}},
			want:    "c71f5baef8cce289c9b7c971cf219e21b787a025af68ad6539b82634fe62819e",
		},
		{
			name:    "an empty dir has a digest.",
			dirName: "test1",
			want:    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name:    "a non-empty dir has a digest.",
			dirName: "test2",
			files:   []fileEntry{{name: "sample.txt", content: "some content."}},
			want:    "388ab80164bbd9d96f132b046b8d09354f68b79a3668da7b507625cd1230dddf",
		},
		{
			name:    "changing a file content changes the digest.",
			dirName: "test3",
			files:   []fileEntry{{name: "sample.txt", content: expandedContent}},
			want:    "5b0e14a923d7239b0a23750a6bbfc837f71e684b8bdc2909d5ff6d90e59449c1",
		},
		{
			name:    "changing a file name changes the digest.",
			dirName: "test4",
			files:   sampleYAML,
			want:    "c38fbc1a99dad628142d0b7e2e05901362623d2b81e316d2cf650b08e93e0cef",
		},
		{
			name:    "changing the root dir name doesn't change the digest.",
			dirName: "test44",
			files:   sampleYAML,
			want:    "c38fbc1a99dad628142d0b7e2e05901362623d2b81e316d2cf650b08e93e0cef",
		},
		{
			name:    "a dir with a nested dir has a digest.",
			dirName: "test5",
			files:   sampleYAML,
			dirs:    []dirEntry{{name: "nested-dir", files: nestedFiles}},
			want:    "5d3c17dae9e208bbb92ee04ff8342abf77cb0959764def4af3ccfe9a2109d4a7",
		},
		{
			name:    "a dir with a nested dir with a different name has a different digest.",
			dirName: "test6",
			files:   sampleYAML,
			dirs:    []dirEntry{{name: "nested-dir2", files: nestedFiles}},
			want:    "db40d79b3a15b17ee9fcc2f49aa73736e0073de6b5a35c459268bb9a31e55139",
		},
	}
}

func directoryExclusionCases() []directoryDigestCase {
	sample := fileEntry{name: "sample.yaml", content: "some content. And some more."}
	sampleYAML := []fileEntry{sample}
	filesWithIgnore := []fileEntry{sample, {name: ".kosli_ignore", content: "logs\n*/logs"}}
	nested := dirEntry{
		name: "nested-dir",
		files: []fileEntry{
			{name: "file1", content: "content1"},
			{name: "file2", content: "content2"},
		},
	}
	nestedWithLogs := nested
	nestedWithLogs.dirs = []dirEntry{
		{name: "logs", files: []fileEntry{{name: "log.txt", content: "this is a log"}}},
	}
	topLogs := dirEntry{name: "logs", files: []fileEntry{{name: "file1", content: "content1"}}}
	return []directoryDigestCase{
		{
			name:         "excluding dirs works with nested dir",
			dirName:      "exclusion1",
			files:        sampleYAML,
			dirs:         []dirEntry{nested, topLogs},
			excludePaths: []string{"logs"},
			want:         "5d3c17dae9e208bbb92ee04ff8342abf77cb0959764def4af3ccfe9a2109d4a7",
		},
		{
			name:         "excluding dirs and files works with nested dir",
			dirName:      "exclusion2",
			files:        sampleYAML,
			dirs:         []dirEntry{nested, topLogs},
			excludePaths: []string{"logs", "nested-dir/file1"},
			want:         "2acbc9efc1f86f89086a9539244946839599b3639da7f4959744c20234cb4f40",
		},
		{
			name:         "excluding dirs using glob pattern works",
			dirName:      "exclusion3",
			files:        sampleYAML,
			dirs:         []dirEntry{nestedWithLogs, topLogs},
			excludePaths: []string{"logs", "*/logs"},
			want:         "5d3c17dae9e208bbb92ee04ff8342abf77cb0959764def4af3ccfe9a2109d4a7",
		},
		{
			name:    ".kosli_ignore is included in the fingerprint",
			dirName: "exclusion4",
			files:   filesWithIgnore,
			dirs:    []dirEntry{nested},
			want:    "4048004ce6f91e8ce27c35e5e857948a46750567cf7c873ee32b120f4318363c",
		},
		{
			name:    "excluding dirs using .kosli_ignore in root works",
			dirName: "exclusion5",
			files:   filesWithIgnore,
			dirs:    []dirEntry{nestedWithLogs, topLogs},
			want:    "4048004ce6f91e8ce27c35e5e857948a46750567cf7c873ee32b120f4318363c",
		},
	}
}

func (suite *DigestTestSuite) createDirWithFiles(name string, files map[string]string) string {
	dirPath := filepath.Join(suite.tmpDir, name)
	err := os.MkdirAll(dirPath, 0777)
	require.NoErrorf(suite.T(), err, "error creating test dir %s", dirPath)
	for path, content := range files {
		suite.createFileWithContent(filepath.Join(dirPath, path), content)
	}
	return dirPath
}

func (suite *DigestTestSuite) createNestedDir(path string, files []fileEntry, dirs []dirEntry) {
	for _, f := range files {
		filePath := filepath.Join(path, f.name)
		suite.createFileWithContent(filePath, f.content)
	}
	for _, d := range dirs {
		nestedPath := filepath.Join(path, d.name)
		err := os.Mkdir(nestedPath, 0777)
		require.NoErrorf(suite.T(), err, "error creating nested test dir %s", nestedPath)
		suite.createNestedDir(nestedPath, d.files, d.dirs)
	}
}

func (suite *DigestTestSuite) TestDirSha256Validation() {
	type args struct {
		name       string
		isFile     bool
		isAbsolute bool
	}
	for _, t := range []struct {
		name        string
		args        args
		errExpected bool
	}{
		{
			name: "non existing path raises an error",
			args: args{
				name: "test1",
			},
			errExpected: true,
		},
		{
			name: "path is a file path but not a directory",
			args: args{
				name:   "test2",
				isFile: true,
			},
			errExpected: true,
		},
		{
			name: "path is an empty string",
			args: args{
				name:       "",
				isAbsolute: true,
			},
			errExpected: true,
		},
	} {
		suite.Run(t.name, func() {
			dirPath := filepath.Join(suite.tmpDir, t.args.name)
			if t.args.isAbsolute {
				dirPath = t.args.name
			}

			if t.args.isFile {
				suite.createFileWithContent(dirPath, "")
			}

			_, err := DirSha256(dirPath, []string{}, logger.NewStandardLogger())
			if t.errExpected {
				require.Errorf(suite.T(), err, "TestDirSha256Validation: error was expected")
			}

		})
	}
}
