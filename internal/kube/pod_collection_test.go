package kube

import (
	"testing"

	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

func TestGetPodsDataFromAllNamespaces(t *testing.T) {
	const nginxFingerprint = "644a70516a26004c97d0d85c7fe1d0c3a67ea8ab7ddf4aff193d9f301670cf36"
	running := podWithStatuses("running", corev1.PodRunning, containerStatus{"nginx:1.21.3", nginxImageID})
	pending := podWithStatuses("pending", corev1.PodPending, containerStatus{"nginx:1.21.3", nginxImageID})
	pending.Namespace = "other"
	client := snapshotClient(t, map[string]runtime.Object{
		clusterPodsPath: apiPodList(running, pending),
	})

	pods, err := client.GetPodsData(&filters.ResourceFilterOptions{}, logger.NewStandardLogger())

	require.NoError(t, err)
	require.Len(t, pods, 1)
	require.Equal(t, "running", pods[0].PodName)
	require.Equal(t, "test-ns", pods[0].Namespace)
	require.Equal(t, map[string]string{"nginx:1.21.3": nginxFingerprint}, pods[0].Digests)
}

func TestGetPodsDataCombinesMatchingNamespaces(t *testing.T) {
	first := podWithStatuses("first", corev1.PodRunning, containerStatus{"nginx:1.21.3", nginxImageID})
	first.Namespace = "app-one"
	second := podWithStatuses("second", corev1.PodFailed, containerStatus{"busybox:latest", busyboxImageID})
	second.Namespace = "app-two"
	client := snapshotClient(t, map[string]runtime.Object{
		namespacesPath:                   apiNamespaceList("app-one", "excluded", "app-two"),
		namespacesPath + "/app-one/pods": apiPodList(first),
		namespacesPath + "/app-two/pods": apiPodList(second),
	})
	filter := &filters.ResourceFilterOptions{IncludeNamesRegex: []string{"^app-"}}

	pods, err := client.GetPodsData(filter, logger.NewStandardLogger())

	require.NoError(t, err)
	require.Len(t, pods, 2)
	namesByNamespace := map[string]string{}
	for _, pod := range pods {
		namesByNamespace[pod.Namespace] = pod.PodName
	}
	require.Equal(t, map[string]string{"app-one": "first", "app-two": "second"}, namesByNamespace)
}

func TestGetPodsDataReturnsNoResultsForAnEmptyNamespace(t *testing.T) {
	client := snapshotClient(t, map[string]runtime.Object{
		namespacesPath:                 apiNamespaceList("busy", "empty"),
		namespacesPath + "/empty/pods": apiPodList(),
	})
	filter := &filters.ResourceFilterOptions{IncludeNamesRegex: []string{"^empty$"}}

	pods, err := client.GetPodsData(filter, logger.NewStandardLogger())

	require.NoError(t, err)
	require.Empty(t, pods)
}

func TestGetPodWorkloadsFromNamedNamespace(t *testing.T) {
	pod := podWithStatuses("web", corev1.PodRunning, containerStatus{"nginx:1.21.3", nginxImageID})
	pod.Namespace = "app"
	client := snapshotClient(t, map[string]runtime.Object{
		namespacesPath + "/app/pods": apiPodList(pod),
	})
	filter := &filters.ResourceFilterOptions{IncludeNames: []string{"app"}}

	workloads, err := client.GetPodWorkloads(filter, logger.NewStandardLogger())

	require.NoError(t, err)
	require.Len(t, workloads, 1)
	require.Len(t, workloads[0].Instances, 1)
	require.Equal(t, "web", workloads[0].Instances[0].ID)
	require.Equal(t, "app", workloads[0].Metadata["k8s.namespace.name"])
	require.Len(t, workloads[0].Components, 1)
	require.NotNil(t, workloads[0].Components[0].Artifact.Fingerprint)
}
