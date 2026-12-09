package aws

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

// Fixture object bodies for the fake-backed S3 tests, with the SHA-256 of each
// body. digest.FileSha256 is a plain SHA-256 of the file content, so a
// single-object bucket fingerprints to the digest of its body.
const (
	fakeReadmeBody       = "# readme\n"
	fakeReadmeSha256     = "4b2b418bbeeb44157535c731f489f6e1dc506a2acd39171ca9afef9f5d17aa7d"
	fakeTemplateBody     = "key: value\n"
	fakeTemplateSha256   = "0ddd3d77338ca222ab064e214bbec3a4547e9d33801912eaacc7b4b4e27e1a91"
	fakeNotesBody        = "some notes\n"
	fakeS3TestBucketName = "test-bucket"
)

func (suite *AWSTestSuite) TestGetS3DataFromClient() {
	for _, t := range slices.Concat(
		s3FingerprintCases(),
		s3ObjectFilterCases(),
		s3ObjectTimestampCases(),
		s3FailureCases(),
	) {
		suite.Run(t.name, func() {
			client := &FakeS3Client{
				Bucket:            fakeS3TestBucketName,
				Objects:           t.objects,
				LastModified:      t.lastModified,
				PageSize:          t.pageSize,
				ListObjectsV2Err:  t.listErr,
				DownloadObjectErr: t.downloadErr,
			}

			data, err := getS3DataFromClient(client, S3SnapshotOptions{
				Bucket: fakeS3TestBucketName,
				Filter: S3ObjectFilter{
					IncludePaths: t.includePaths,
					IncludeRegex: t.includeRegex,
					ExcludePaths: t.excludePaths,
					ExcludeRegex: t.excludeRegex,
				},
				Limits: DefaultDownloadLimits,
			}, logger.NewStandardLogger())

			if t.wantErr {
				require.Error(suite.T(), err)
				if t.wantErrMsg != "" {
					require.Contains(suite.T(), err.Error(), t.wantErrMsg)
				}
				return
			}
			require.NoError(suite.T(), err)
			require.Len(suite.T(), data, 1)

			require.Len(suite.T(), data[0].Digests, 1, "the bucket is the only artifact")
			require.Contains(suite.T(), data[0].Digests, fakeS3TestBucketName)
			require.NotEmpty(suite.T(), data[0].Digests[fakeS3TestBucketName])
			if t.wantFingerprint != "" {
				require.Equal(suite.T(), t.wantFingerprint, data[0].Digests[fakeS3TestBucketName])
			}
			if t.wantLastModified != 0 {
				require.Equal(suite.T(), t.wantLastModified, data[0].LastModifiedTimestamp)
			}
		})
	}
}

type s3DataTestCase struct {
	name             string
	objects          map[string][]byte
	lastModified     map[string]time.Time
	pageSize         int
	includePaths     []string
	includeRegex     []string
	excludePaths     []string
	excludeRegex     []string
	listErr          error
	downloadErr      error
	wantFingerprint  string // only asserted when set
	wantLastModified int64  // only asserted when non-zero
	wantErr          bool
	wantErrMsg       string
}

func s3FingerprintCases() []s3DataTestCase {
	return []s3DataTestCase{
		{
			name: "a single object is fingerprinted as a file and named after the bucket",
			objects: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
			},
			wantFingerprint: fakeReadmeSha256,
		},
		{
			name: "a single nested object is still fingerprinted as a file",
			objects: map[string][]byte{
				"dummy/dummy_2/template.yml": []byte(fakeTemplateBody),
			},
			wantFingerprint: fakeTemplateSha256,
		},
		{
			name: "multiple objects are fingerprinted as a directory named after the bucket",
			objects: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
				"notes.txt": []byte(fakeNotesBody),
				"a/b/c.yml": []byte(fakeTemplateBody),
			},
		},
		{
			name: "folder markers are skipped, leaving a single file",
			objects: map[string][]byte{
				"dummy/":          nil,
				"dummy/dummy_2/":  nil,
				"dummy/README.md": []byte(fakeReadmeBody),
			},
			wantFingerprint: fakeReadmeSha256,
		},
		{
			name: "objects spread over several pages are all downloaded",
			objects: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
				"notes.txt": []byte(fakeNotesBody),
				"other.yml": []byte(fakeTemplateBody),
			},
			pageSize: 1,
		},
	}
}

func s3ObjectFilterCases() []s3DataTestCase {
	return []s3DataTestCase{
		{
			name: "includePaths selects a single object",
			objects: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
				"notes.txt": []byte(fakeNotesBody),
			},
			includePaths:    []string{"README.md"},
			wantFingerprint: fakeReadmeSha256,
		},
		{
			name: "includePaths matches a nested path by prefix",
			objects: map[string][]byte{
				"README.md":                  []byte(fakeReadmeBody),
				"dummy/dummy_2/template.yml": []byte(fakeTemplateBody),
			},
			includePaths:    []string{"dummy/dummy_2"},
			wantFingerprint: fakeTemplateSha256,
		},
		{
			name: "a leading slash in includePaths is ignored",
			objects: map[string][]byte{
				"README.md":                  []byte(fakeReadmeBody),
				"dummy/dummy_2/template.yml": []byte(fakeTemplateBody),
			},
			includePaths:    []string{"/dummy/dummy_2"},
			wantFingerprint: fakeTemplateSha256,
		},
		{
			name: "includeRegex selects matching objects",
			objects: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
				"notes.txt": []byte(fakeNotesBody),
			},
			includeRegex:    []string{`.*\.md$`},
			wantFingerprint: fakeReadmeSha256,
		},
		{
			name: "excludePaths removes matching objects",
			objects: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
				"notes.txt": []byte(fakeNotesBody),
			},
			excludePaths:    []string{"notes.txt"},
			wantFingerprint: fakeReadmeSha256,
		},
		{
			name: "excludeRegex removes matching objects",
			objects: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
				"notes.txt": []byte(fakeNotesBody),
			},
			excludeRegex:    []string{`.*\.txt$`},
			wantFingerprint: fakeReadmeSha256,
		},
	}
}

func s3ObjectTimestampCases() []s3DataTestCase {
	earlier := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	later := time.Date(2024, 3, 20, 8, 0, 0, 0, time.UTC)
	muchLater := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

	return []s3DataTestCase{
		{
			name: "the reported timestamp is the newest matched object",
			objects: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
				"notes.txt": []byte(fakeNotesBody),
			},
			lastModified: map[string]time.Time{
				"README.md": earlier,
				"notes.txt": later,
			},
			wantLastModified: later.Unix(),
		},
		{
			name: "objects filtered out do not affect the reported timestamp",
			objects: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
				"notes.txt": []byte(fakeNotesBody),
				"skip.txt":  []byte(fakeNotesBody),
			},
			lastModified: map[string]time.Time{
				"README.md": earlier,
				"notes.txt": later,
				"skip.txt":  muchLater,
			},
			excludePaths:     []string{"skip.txt"},
			wantLastModified: later.Unix(),
		},
	}
}

func s3FailureCases() []s3DataTestCase {
	return []s3DataTestCase{
		{
			name: "an invalid include regex is an error",
			objects: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
			},
			includeRegex: []string{"invalid["},
			wantErr:      true,
			wantErrMsg:   "invalid path regex pattern",
		},
		{
			name: "an invalid exclude regex is an error",
			objects: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
			},
			excludeRegex: []string{"invalid["},
			wantErr:      true,
			wantErrMsg:   "invalid path regex pattern",
		},
		{
			name: "a listing error propagates",
			objects: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
			},
			listErr: fmt.Errorf("simulated AWS listing error"),
			wantErr: true,
		},
		{
			name: "a download error propagates",
			objects: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
			},
			downloadErr: fmt.Errorf("simulated AWS download error"),
			wantErr:     true,
		},
	}
}

// fakeEmptyBucketSha256 is the fingerprint of an empty directory, which a
// bucket with nothing to fingerprint is reported with.
const fakeEmptyBucketSha256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

// A bucket with nothing to fingerprint is still the one artifact of the
// snapshot, whether it lists no objects or the filters leave none. Only the
// log line tells the two apart, since a filter that leaves nothing may be
// mistyped.
func (suite *AWSTestSuite) TestGetS3DataFromClientReportsNothingToFingerprintAsAnEmptyBucket() {
	readme := map[string][]byte{"README.md": []byte(fakeReadmeBody)}
	const (
		emptyBucketLog = "bucket [" + fakeS3TestBucketName + "] holds no objects; reporting it as an empty bucket\n"
		filteredLog    = "[warning] no object in bucket [" + fakeS3TestBucketName + "] matches the include and exclude filters (or the bucket is empty); reporting it as an empty bucket\n"
	)
	for _, t := range []struct {
		name         string
		objects      map[string][]byte
		includePaths []string
		includeRegex []string
		excludePaths []string
		excludeRegex []string
		wantInfo     string
		wantWarning  string
	}{
		{name: "no objects at all", objects: map[string][]byte{}, wantInfo: emptyBucketLog},
		{name: "only folder markers", objects: map[string][]byte{"dummy/": nil, "dummy/dummy_2/": nil}, wantInfo: emptyBucketLog},
		{name: "--include matches nothing", objects: readme, includePaths: []string{"non-existing.md"}, wantWarning: filteredLog},
		{name: "--include-regex matches nothing", objects: readme, includeRegex: []string{`.*\.yml$`}, wantWarning: filteredLog},
		{name: "--exclude removes everything", objects: readme, excludePaths: []string{"README.md"}, wantWarning: filteredLog},
		{name: "--exclude-regex removes everything", objects: readme, excludeRegex: []string{`.*\.md$`}, wantWarning: filteredLog},
		{name: "an empty bucket with a filter set", objects: map[string][]byte{}, includePaths: []string{"README.md"}, wantWarning: filteredLog},
	} {
		suite.Run(t.name, func() {
			client := &FakeS3Client{Bucket: fakeS3TestBucketName, Objects: t.objects}
			var info, warnings bytes.Buffer

			data, err := getS3DataFromClient(client, S3SnapshotOptions{
				Bucket: fakeS3TestBucketName,
				Filter: S3ObjectFilter{
					IncludePaths: t.includePaths,
					IncludeRegex: t.includeRegex,
					ExcludePaths: t.excludePaths,
					ExcludeRegex: t.excludeRegex,
				},
				Limits: DefaultDownloadLimits,
			}, logger.NewLogger(&info, &warnings, false))

			require.NoError(suite.T(), err)
			require.Equal(suite.T(), []*S3Data{{
				Digests:               map[string]string{fakeS3TestBucketName: fakeEmptyBucketSha256},
				LastModifiedTimestamp: 0,
			}}, data)
			require.Equal(suite.T(), t.wantInfo, info.String())
			require.Equal(suite.T(), t.wantWarning, warnings.String())
		})
	}
}

// TestGetS3DataFromClientFilterEquivalence asserts that filtering a bucket down
// to a subset produces the same fingerprint as a bucket that only ever held
// that subset. This pins down what the filters select without hardcoding
// directory digests, which the include/exclude cases in TestGetS3DataFromClient
// cannot do once more than one object survives filtering.
func (suite *AWSTestSuite) TestGetS3DataFromClientFilterEquivalence() {
	allObjects := map[string][]byte{
		"README.md":                  []byte(fakeReadmeBody),
		"notes.txt":                  []byte(fakeNotesBody),
		"dummy/dummy_2/template.yml": []byte(fakeTemplateBody),
	}

	fingerprint := func(objects map[string][]byte, includePaths, includeRegex, excludePaths, excludeRegex []string) string {
		client := &FakeS3Client{Bucket: fakeS3TestBucketName, Objects: objects}
		data, err := getS3DataFromClient(client, S3SnapshotOptions{
			Bucket: fakeS3TestBucketName,
			Filter: S3ObjectFilter{
				IncludePaths: includePaths,
				IncludeRegex: includeRegex,
				ExcludePaths: excludePaths,
				ExcludeRegex: excludeRegex,
			},
			Limits: DefaultDownloadLimits,
		}, logger.NewStandardLogger())
		require.NoError(suite.T(), err)
		require.Len(suite.T(), data, 1)
		require.Len(suite.T(), data[0].Digests, 1)
		for _, digest := range data[0].Digests {
			return digest
		}
		return ""
	}

	for _, t := range []struct {
		name           string
		includePaths   []string
		includeRegex   []string
		excludePaths   []string
		excludeRegex   []string
		expectedSubset map[string][]byte
	}{
		{
			name:         "includePaths keeps only the named prefix",
			includePaths: []string{"dummy"},
			expectedSubset: map[string][]byte{
				"dummy/dummy_2/template.yml": []byte(fakeTemplateBody),
			},
		},
		{
			name:         "excludePaths drops only the named prefix",
			excludePaths: []string{"dummy"},
			expectedSubset: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
				"notes.txt": []byte(fakeNotesBody),
			},
		},
		{
			name:         "includeRegex keeps every matching key",
			includeRegex: []string{`.*\.(md|txt)$`},
			expectedSubset: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
				"notes.txt": []byte(fakeNotesBody),
			},
		},
		{
			name:         "excludeRegex drops every matching key",
			excludeRegex: []string{`^dummy/.*`},
			expectedSubset: map[string][]byte{
				"README.md": []byte(fakeReadmeBody),
				"notes.txt": []byte(fakeNotesBody),
			},
		},
	} {
		suite.Run(t.name, func() {
			filtered := fingerprint(allObjects, t.includePaths, t.includeRegex, t.excludePaths, t.excludeRegex)
			unfiltered := fingerprint(t.expectedSubset, nil, nil, nil, nil)
			require.Equal(suite.T(), unfiltered, filtered,
				"filtering the full bucket should fingerprint identically to a bucket holding only the expected subset")
		})
	}
}

func (suite *AWSTestSuite) TestGetS3DataFromClientRejectsKeysWithDotDotSegments() {
	trustedBody := []byte("trusted release content\n")
	attackerBody := []byte("attacker controlled content\n")

	poisoned := &FakeS3Client{
		Bucket: fakeS3TestBucketName,
		Objects: map[string][]byte{
			"protected/release.bin":                      trustedBody,
			"uploads/user-a/../../protected/release.bin": attackerBody,
		},
	}

	_, err := getS3DataFromClient(poisoned, S3SnapshotOptions{Bucket: fakeS3TestBucketName, Limits: DefaultDownloadLimits}, logger.NewStandardLogger())
	require.Error(suite.T(), err, "a key containing a \"..\" segment must fail the snapshot instead of silently overwriting another object's download")
	require.Contains(suite.T(), err.Error(), "uploads/user-a/../../protected/release.bin")
}

// Neither key holds a ".." segment; both fold onto one virtual path.
func (suite *AWSTestSuite) TestGetS3DataFromClientCollidingKeysAreAnError() {
	message := requireS3CollisionError(suite.T(), map[string][]byte{
		"a//b": []byte(fakeReadmeBody),
		"a/b":  []byte(fakeTemplateBody),
	})
	require.Contains(suite.T(), message, "[a//b]", "the error must name both colliding keys")
	require.Contains(suite.T(), message, "[a/b]", "the error must name both colliding keys")
}

// An object "a" alongside the prefix "a/" is legal in S3 and impossible in a
// directory tree.
func (suite *AWSTestSuite) TestGetS3DataFromClientObjectAndPrefixCollideAreAnError() {
	message := requireS3CollisionError(suite.T(), map[string][]byte{
		"a":   []byte(fakeReadmeBody),
		"a/b": []byte(fakeTemplateBody),
	})
	require.Contains(suite.T(), message, "object key [a]", "the error must name the object")
	require.Contains(suite.T(), message, "object key [a/b]", "the error must name an object under the prefix")
}

func requireS3CollisionError(t *testing.T, objects map[string][]byte) string {
	t.Helper()
	client := &FakeS3Client{Bucket: fakeS3TestBucketName, Objects: objects}
	_, err := getS3DataFromClient(client, S3SnapshotOptions{Bucket: fakeS3TestBucketName, Limits: DefaultDownloadLimits}, logger.NewStandardLogger())
	require.Error(t, err)
	require.Contains(t, err.Error(), "--exclude-regex")
	return err.Error()
}

// Equal fingerprints mean the odd-shaped keys landed on the same paths as the
// plain ones.
func (suite *AWSTestSuite) TestGetS3DataFromClientKeepsTodaysLayoutForUnusualKeys() {
	unusualBody := []byte("unusual key content\n")
	otherBody := []byte("other content\n")
	thirdBody := []byte("third content\n")

	unusual := &FakeS3Client{
		Bucket: fakeS3TestBucketName,
		Objects: map[string][]byte{
			"/lead.txt": unusualBody,
			"a//b":      otherBody,
			"./c.txt":   thirdBody,
			`d\e.txt`:   []byte(fakeNotesBody),
		},
	}
	today := &FakeS3Client{
		Bucket: fakeS3TestBucketName,
		Objects: map[string][]byte{
			"lead.txt": unusualBody,
			"a/b":      otherBody,
			"c.txt":    thirdBody,
			`d\e.txt`:  []byte(fakeNotesBody),
		},
	}

	unusualData, err := getS3DataFromClient(unusual, S3SnapshotOptions{Bucket: fakeS3TestBucketName, Limits: DefaultDownloadLimits}, logger.NewStandardLogger())
	require.NoError(suite.T(), err)
	todayData, err := getS3DataFromClient(today, S3SnapshotOptions{Bucket: fakeS3TestBucketName, Limits: DefaultDownloadLimits}, logger.NewStandardLogger())
	require.NoError(suite.T(), err)
	require.Len(suite.T(), unusualData, 1)
	require.Len(suite.T(), todayData, 1)

	require.Equal(suite.T(), todayData[0].Digests, unusualData[0].Digests,
		"odd-shaped keys accepted by the containment rule must still fingerprint identically to the plain keys they land on")
}
