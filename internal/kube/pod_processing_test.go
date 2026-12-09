package kube

import (
	"testing"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
)

// TestProcessPodsWithFailedPodsWithoutImageIDs tests that failed pods without image IDs
// are skipped and do not result in nil entries in the returned slice
// This relates to issue https://github.com/kosli-dev/server/issues/4448
func TestProcessPodsWithFailedPodsWithoutImageIDs(t *testing.T) {
	testLogger := logger.NewStandardLogger()

	// Failed pods with an empty image ID should be skipped.
	pods := []corev1.Pod{
		podWithStatuses("running-pod", corev1.PodRunning, containerStatus{"nginx:1.21.3", nginxImageID}),
		podWithStatuses("failed-pod-without-imageid", corev1.PodFailed, containerStatus{"nginx:1.21.3", ""}),
		podWithStatuses("another-running-pod", corev1.PodRunning, containerStatus{
			image:   "nginx:1.21.0",
			imageID: "docker-pullable://nginx@sha256:123a70516a26004c97d0d85c7fe1d0c3a67ea8ab7ddf4aff193d9f301670cf36",
		}),
		podWithStatuses("another-failed-pod-without-imageid", corev1.PodFailed, containerStatus{"busybox:latest", ""}),
	}
	for i := range pods {
		pods[i].Status.ContainerStatuses[0].Name = "container1"
	}

	result, err := ProcessPods(pods, testLogger)
	require.NoError(t, err, "ProcessPods should not return an error")

	// We should only get 2 pods (the two running ones), not 4
	require.Equal(t, 2, len(result), "Expected only running pods to be included")

	// Verify no nil entries
	for i, podData := range result {
		require.NotNil(t, podData, "Pod data at index %d should not be nil", i)
	}

	// Verify the correct pods are included
	podNames := make([]string, len(result))
	for i, podData := range result {
		podNames[i] = podData.PodName
	}
	require.Contains(t, podNames, "running-pod")
	require.Contains(t, podNames, "another-running-pod")
	require.NotContains(t, podNames, "failed-pod-without-imageid")
	require.NotContains(t, podNames, "another-failed-pod-without-imageid")
}

// TestProcessPodsWithRunningPodWithoutImageID checks that one Running pod with an empty
// image ID does not abort the snapshot for every other pod.
// See https://github.com/kosli-dev/cli/issues/1194
func TestProcessPodsWithRunningPodWithoutImageID(t *testing.T) {
	pods := &corev1.PodList{
		Items: []corev1.Pod{
			podWithStatuses("running-pod", corev1.PodRunning, containerStatus{"nginx:1.21.3", nginxImageID}),
			podWithStatuses("running-pod-without-imageid", corev1.PodRunning, containerStatus{"nginx:1.21.3", ""}),
			podWithStatuses("another-running-pod", corev1.PodRunning, containerStatus{"busybox:latest", busyboxImageID}),
		},
	}

	result, err := ProcessPods(pods.Items, logger.NewStandardLogger())
	require.NoError(t, err, "a Running pod without an image ID must not abort the snapshot")

	podNames := []string{}
	for _, podData := range result {
		require.NotNil(t, podData)
		podNames = append(podNames, podData.PodName)
	}
	require.ElementsMatch(t, []string{"running-pod", "another-running-pod"}, podNames)
}
