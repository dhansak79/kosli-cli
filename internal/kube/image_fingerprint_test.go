package kube

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestImageFingerprint(t *testing.T) {
	const sha = "644a70516a26004c97d0d85c7fe1d0c3a67ea8ab7ddf4aff193d9f301670cf36"
	for _, tc := range []struct {
		name    string
		imageID string
		want    string
	}{
		{name: "dockershim reference with digest", imageID: "docker-pullable://nginx@sha256:" + sha, want: sha},
		{name: "dockershim bare digest", imageID: "docker://sha256:" + sha, want: sha},
		{name: "containerd reference with digest", imageID: "docker.io/library/nginx@sha256:" + sha, want: sha},
		{name: "reference with tag and digest", imageID: "ghcr.io/org/app:v1@sha256:" + sha, want: sha},
		{name: "bare digest of a locally loaded image", imageID: "sha256:" + sha, want: sha},
		{name: "empty", imageID: ""},
		{name: "too short to hold a digest", imageID: "sha256:abc"},
		{name: "reference without a digest", imageID: "nginx:1.21.3"},
		{name: "sha512 digest", imageID: "sha512:" + sha + sha},
		{name: "upper-case hex", imageID: "sha256:" + strings.ToUpper(sha)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := imageFingerprint(tc.imageID)
			if tc.want == "" {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
