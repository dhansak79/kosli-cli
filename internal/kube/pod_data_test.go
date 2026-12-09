package kube

import (
	"bytes"
	"io"
	"testing"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
)

// TestNewPodData covers containers without an image ID, which is a transient state on
// a healthy cluster (image still pulling, kubelet status not yet populated) and must
// never abort the snapshot. See https://github.com/kosli-dev/cli/issues/1194
func TestNewPodData(t *testing.T) {
	const nginxSha = "644a70516a26004c97d0d85c7fe1d0c3a67ea8ab7ddf4aff193d9f301670cf36"
	for _, tc := range []struct {
		name        string
		pod         corev1.Pod
		wantDigests map[string]string
		wantSkipped bool
		wantWarning string
	}{
		{
			name:        "a Running pod whose only container has no image ID is skipped, not an error",
			pod:         podWithStatuses("pod", corev1.PodRunning, containerStatus{"nginx:1.21.3", ""}),
			wantSkipped: true,
			wantWarning: "skipping Running pod pod in namespace test-ns as none of its containers has a usable image ID: container-0 (empty image ID)",
		},
		{
			name:        "a Failed pod whose only container has no image ID is skipped",
			pod:         podWithStatuses("pod", corev1.PodFailed, containerStatus{"nginx:1.21.3", ""}),
			wantSkipped: true,
			wantWarning: "skipping Failed pod pod in namespace test-ns",
		},
		{
			name:        "a Running pod whose only container has a malformed image ID is skipped, not an error",
			pod:         podWithStatuses("pod", corev1.PodRunning, containerStatus{"nginx:1.21.3", "sha256:abc"}),
			wantSkipped: true,
			wantWarning: "skipping Running pod pod in namespace test-ns",
		},
		{
			name:        "a Running pod with no container statuses yet is skipped",
			pod:         podWithStatuses("pod", corev1.PodRunning),
			wantSkipped: true,
			wantWarning: "skipping Running pod pod in namespace test-ns as none of its containers has a usable image ID\n",
		},
		{
			name: "a Running pod is reported with the digests of the containers that have an image ID",
			pod: podWithStatuses("pod", corev1.PodRunning,
				containerStatus{"nginx:1.21.3", nginxImageID},
				containerStatus{"busybox:latest", ""}),
			wantDigests: map[string]string{"nginx:1.21.3": nginxSha},
			wantWarning: "Running pod pod in namespace test-ns has containers without a usable image ID, reporting it without them: container-1 (empty image ID)",
		},
		{
			name: "a Failed pod is reported with the digests of the containers that have an image ID",
			pod: podWithStatuses("pod", corev1.PodFailed,
				containerStatus{"busybox:latest", ""},
				containerStatus{"nginx:1.21.3", nginxImageID}),
			wantDigests: map[string]string{"nginx:1.21.3": nginxSha},
			wantWarning: "reporting it without them: container-0 (empty image ID)",
		},
		{
			name:        "a pod whose containers all have an image ID is reported without a warning",
			pod:         podWithStatuses("pod", corev1.PodRunning, containerStatus{"nginx:1.21.3", nginxImageID}),
			wantDigests: map[string]string{"nginx:1.21.3": nginxSha},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var warnings bytes.Buffer
			got, err := NewPodData(&tc.pod, logger.NewLogger(io.Discard, &warnings, false))
			require.NoError(t, err)
			if tc.wantWarning == "" {
				require.Empty(t, warnings.String())
			} else {
				require.Contains(t, warnings.String(), tc.wantWarning)
			}
			if tc.wantSkipped {
				require.Nil(t, got, "expected the pod to be skipped")
				return
			}
			require.NotNil(t, got, "expected the pod to be reported")
			require.Equal(t, tc.wantDigests, got.Digests)
		})
	}
}

// TestNewPodDataArtifactName covers the name an artifact is reported under when the
// runtime has no tagged name for the image, which happens whenever a digest-pinned
// image is pulled on a node that does not already hold it under a tag.
// See https://github.com/kosli-dev/cli/issues/1203
func TestNewPodDataArtifactName(t *testing.T) {
	for _, tc := range podArtifactNameCases() {
		t.Run(tc.name, func(t *testing.T) {
			var warnings bytes.Buffer
			got, err := NewPodData(&tc.pod, logger.NewLogger(io.Discard, &warnings, false))
			require.NoError(t, err)
			require.NotNil(t, got, "expected the pod to be reported")
			require.Equal(t, tc.wantDigests, got.Digests)
			require.Empty(t, warnings.String())
		})
	}
}

type podArtifactNameCase struct {
	name        string
	pod         corev1.Pod
	wantDigests map[string]string
}

func podArtifactNameCases() []podArtifactNameCase {
	const (
		nginxSha    = "644a70516a26004c97d0d85c7fe1d0c3a67ea8ab7ddf4aff193d9f301670cf36"
		busyboxSha  = "123a70516a26004c97d0d85c7fe1d0c3a67ea8ab7ddf4aff193d9f301670cf36"
		imageID     = "sha256:8dd77ef2d82eade8dcf2c08ea032bd9cba04c9d28ace2ccf08ad6804c27bf14f"
		imageIDSha  = "8dd77ef2d82eade8dcf2c08ea032bd9cba04c9d28ace2ccf08ad6804c27bf14f"
		nginxDigest = "nginx:1.25@sha256:644a70516a26004c97d0d85c7fe1d0c3a67ea8ab7ddf4aff193d9f301670cf36"
	)
	return []podArtifactNameCase{
		{
			name:        "the runtime's name is used when it has one",
			pod:         podWithSpec("pod", []string{nginxDigest}, containerStatus{"docker.io/library/nginx:1.25", nginxImageID}),
			wantDigests: map[string]string{"docker.io/library/nginx:1.25": nginxSha},
		},
		{
			name:        "a bare image ID falls back to the spec image, normalized to its tag",
			pod:         podWithSpec("pod", []string{nginxDigest}, containerStatus{imageID, nginxImageID}),
			wantDigests: map[string]string{"docker.io/library/nginx:1.25": nginxSha},
		},
		{
			name:        "the fallback name matches what the runtime reports for the same image",
			pod:         podWithSpec("pod", []string{"nginx:1.25"}, containerStatus{imageID, nginxImageID}),
			wantDigests: map[string]string{"docker.io/library/nginx:1.25": nginxSha},
		},
		{
			name:        "a spec image with no tag falls back to the image ID, not to :latest",
			pod:         podWithSpec("pod", []string{"nginx@sha256:" + nginxSha}, containerStatus{imageID, nginxImageID}),
			wantDigests: map[string]string{"nginx@sha256:" + nginxSha: nginxSha},
		},
		{
			name:        "a bare image ID with no spec containers at all falls back to the image ID",
			pod:         podWithStatuses("pod", corev1.PodRunning, containerStatus{imageID, nginxImageID}),
			wantDigests: map[string]string{"nginx@sha256:" + nginxSha: nginxSha},
		},
		{
			name: "a spec container whose name does not match is not used",
			pod: func() corev1.Pod {
				pod := podWithStatuses("pod", corev1.PodRunning, containerStatus{imageID, nginxImageID})
				pod.Spec = corev1.PodSpec{Containers: []corev1.Container{
					{Name: "sidecar", Image: "busybox:1.36"},
				}}
				return pod
			}(),
			wantDigests: map[string]string{"nginx@sha256:" + nginxSha: nginxSha},
		},
		{
			name:        "a spec image that is itself a bare digest falls back to the image ID",
			pod:         podWithSpec("pod", []string{imageID}, containerStatus{imageID, nginxImageID}),
			wantDigests: map[string]string{"nginx@sha256:" + nginxSha: nginxSha},
		},
		{
			// a bare-digest ImageID, so this reaches the last fallback rather than
			// returning at the isNamed(imageID) check above it
			name:        "a container status with no name and no named image ID is reported under the digest",
			pod:         podWithStatuses("pod", corev1.PodRunning, containerStatus{"", imageID}),
			wantDigests: map[string]string{imageID: imageIDSha},
		},
		{
			name: "two digest-pinned containers keep distinct names",
			pod: podWithSpec("pod",
				[]string{nginxDigest, "busybox:1.36@sha256:" + busyboxSha},
				containerStatus{imageID, nginxImageID},
				containerStatus{"sha256:99aa70516a26004c97d0d85c7fe1d0c3a67ea8ab7ddf4aff193d9f301670cf36", busyboxImageID}),
			wantDigests: map[string]string{
				"docker.io/library/nginx:1.25":   nginxSha,
				"docker.io/library/busybox:1.36": busyboxSha,
			},
		},
	}
}
