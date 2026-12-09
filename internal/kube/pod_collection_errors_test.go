package kube

import (
	"net/http"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

func TestNewK8sClientSetReportsMissingKubeconfig(t *testing.T) {
	client, err := NewK8sClientSet(filepath.Join(t.TempDir(), "missing"))

	require.ErrorContains(t, err, "could not build config from flags")
	require.Nil(t, client)
}

func apiListDenied() *metav1.Status {
	return &metav1.Status{
		TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "Status"},
		Status:   metav1.StatusFailure,
		Reason:   metav1.StatusReasonForbidden,
		Message:  "test API denied the list request",
		Code:     http.StatusForbidden,
	}
}

func TestSnapshotCollectionErrors(t *testing.T) {
	denied := apiListDenied()
	for _, tc := range []struct {
		name      string
		filter    filters.ResourceFilterOptions
		responses map[string]runtime.Object
		wantError string
	}{
		{
			name:      "cluster-wide pod list denied",
			responses: map[string]runtime.Object{clusterPodsPath: denied},
			wantError: "could not list pods on cluster scope: " + denied.Message,
		},
		{
			name:      "namespace discovery denied",
			filter:    filters.ResourceFilterOptions{IncludeNamesRegex: []string{"^app-"}},
			responses: map[string]runtime.Object{namespacesPath: denied},
			wantError: "could not list namespaces on cluster scope: " + denied.Message,
		},
		{
			name:      "invalid namespace regex",
			filter:    filters.ResourceFilterOptions{IncludeNamesRegex: []string{"["}},
			responses: map[string]runtime.Object{namespacesPath: apiNamespaceList("app")},
			wantError: "could not filter namespaces: invalid include name regex pattern [",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := snapshotClient(t, tc.responses)
			testLogger := logger.NewStandardLogger()

			pods, err := client.GetPodsData(&tc.filter, testLogger)
			require.ErrorContains(t, err, tc.wantError)
			require.Empty(t, pods)

			workloads, err := client.GetPodWorkloads(&tc.filter, testLogger)
			require.ErrorContains(t, err, tc.wantError)
			require.Empty(t, workloads)
		})
	}
}

func TestGetPodsDataDiscardsPartialResults(t *testing.T) {
	const (
		readablePodsPath = namespacesPath + "/app-readable/pods"
		deniedPodsPath   = namespacesPath + "/app-denied/pods"
	)
	pod := podWithStatuses("visible", corev1.PodRunning, containerStatus{"nginx:1.21.3", nginxImageID})
	pod.Namespace = "app-readable"
	denied := apiListDenied()
	handler := snapshotAPIHandler(t, map[string]runtime.Object{
		readablePodsPath: apiPodList(pod),
		deniedPodsPath:   denied,
	})

	// Send the successful list before rejecting the other namespace so the
	// caller must discard the available pod when it gets the error.
	listServed := make(chan struct{})
	markListServed := sync.OnceFunc(func() { close(listServed) })
	client := snapshotClientWithHandler(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == deniedPodsPath {
			select {
			case <-listServed:
			case <-time.After(5 * time.Second):
				t.Error("the readable namespace was not listed")
			}
		}
		handler.ServeHTTP(w, r)
		if r.URL.Path == readablePodsPath {
			markListServed()
		}
	}))
	filter := &filters.ResourceFilterOptions{IncludeNames: []string{"app-readable", "app-denied"}}

	pods, err := client.GetPodsData(filter, logger.NewStandardLogger())

	require.ErrorContains(t, err, "could not list pods on namespace app-denied: "+denied.Message)
	require.Empty(t, pods)
}
