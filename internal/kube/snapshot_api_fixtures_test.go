package kube

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

const (
	clusterPodsPath = "/api/v1/pods"
	namespacesPath  = "/api/v1/namespaces"
)

// snapshotClient uses the real client-go request and decoding paths against a
// local server that only serves the requests the test expects.
func snapshotClient(t *testing.T, responses map[string]runtime.Object) *K8SConnection {
	t.Helper()
	return snapshotClientWithHandler(t, snapshotAPIHandler(t, responses))
}

func snapshotClientWithHandler(t *testing.T, handler http.Handler) *K8SConnection {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	kubeconfig := fmt.Sprintf(`apiVersion: v1
kind: Config
clusters:
- name: test
  cluster:
    server: %s
contexts:
- name: test
  context:
    cluster: test
    user: test
current-context: test
users:
- name: test
  user: {}
`, server.URL)
	filename := filepath.Join(t.TempDir(), "kubeconfig")
	require.NoError(t, os.WriteFile(filename, []byte(kubeconfig), 0600))
	client, err := NewK8sClientSet(filename)
	require.NoError(t, err)
	return client
}

func snapshotAPIHandler(t *testing.T, responses map[string]runtime.Object) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response, ok := responses[r.URL.Path]
		if !ok || r.Method != http.MethodGet {
			t.Errorf("unexpected Kubernetes request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if status, ok := response.(*metav1.Status); ok {
			w.WriteHeader(int(status.Code))
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("write Kubernetes response: %v", err)
		}
	}
}

func apiPodList(pods ...corev1.Pod) *corev1.PodList {
	return &corev1.PodList{
		TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "PodList"},
		Items:    pods,
	}
}

func apiNamespaceList(names ...string) *corev1.NamespaceList {
	items := make([]corev1.Namespace, 0, len(names))
	for _, name := range names {
		items = append(items, corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name}})
	}
	return &corev1.NamespaceList{
		TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "NamespaceList"},
		Items:    items,
	}
}
