package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/kosli-dev/cli/internal/aws"
	"github.com/stretchr/testify/require"
)

func TestSnapshotS3DryRunAppliesFiltersInBothModes(t *testing.T) {
	objects := map[string][]byte{
		"chosen/report.txt": []byte("snapshot contents"),
		"skip/notes.txt":    []byte("excluded contents"),
	}
	sum := sha256.Sum256(objects["chosen/report.txt"])
	content := &aws.FakeS3Client{Bucket: "fixture", Objects: objects}
	metadata := &aws.FakeS3Client{
		Bucket:  "fixture",
		Objects: objects,
		Checksums: map[string]aws.FakeS3Checksum{
			"chosen/report.txt": {SHA256: base64.StdEncoding.EncodeToString(sum[:])},
		},
		DownloadObjectErr: errors.New("metadata mode should not download content"),
	}
	restoreFactory := aws.NewS3ClientFunc
	t.Cleanup(func() { aws.NewS3ClientFunc = restoreFactory })

	tests := []struct {
		name   string
		flags  string
		client *aws.FakeS3Client
	}{
		{name: "content include prefix", flags: "--include chosen/", client: content},
		{name: "content include regex", flags: "--include-regex '^chosen/'", client: content},
		{name: "metadata exclude prefix", flags: "--fingerprint-source metadata --exclude skip/", client: metadata},
		{name: "metadata exclude regex", flags: "--fingerprint-source metadata --exclude-regex '^skip/'", client: metadata},
	}
	const command = "snapshot s3 test-env --bucket fixture --host http://127.0.0.1:1 --org test-org --api-token test-token --dry-run "
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			aws.NewS3ClientFunc = func(*aws.AWSStaticCreds) (aws.S3API, error) { return tt.client, nil }

			_, combined, _, _, err := executeCommandC(command + tt.flags)

			require.NoError(t, err, "%s", combined)
			require.Contains(t, combined, `"fixture": "`+hex.EncodeToString(sum[:])+`"`)
		})
	}
}
