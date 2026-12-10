package kube

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"

	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

type podListTransport func(*http.Request) (*http.Response, error)

func (transport podListTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func TestNamespacePodListingLimitsConcurrentRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		names := make([]string, 50)
		responses := make(map[string]runtime.Object, len(names))
		for i := range names {
			names[i] = fmt.Sprintf("test-%d", i)
			responses[namespacesPath+"/"+names[i]+"/pods"] = apiPodList()
		}
		handler := snapshotAPIHandler(t, responses)
		requests := make(chan struct{}, len(names))
		release := make(chan struct{})
		clientset, err := kubernetes.NewForConfig(&rest.Config{
			Host:  "http://kubernetes.example",
			QPS:   clientQPS,
			Burst: clientBurst,
			Transport: podListTransport(func(req *http.Request) (*http.Response, error) {
				requests <- struct{}{}
				<-release
				recorder := httptest.NewRecorder()
				handler.ServeHTTP(recorder, req)
				return recorder.Result(), nil
			}),
		})
		require.NoError(t, err)

		client := &K8SConnection{clientset}
		done := make(chan error, 1)
		go func() {
			_, err := client.GetPodsData(&filters.ResourceFilterOptions{IncludeNames: names}, logger.NewStandardLogger())
			done <- err
		}()

		// All admitted requests wait in the transport until the test observes
		// how many started. The remaining request can start once a slot frees.
		synctest.Wait()
		inFlight := len(requests)
		close(release)

		require.NoError(t, <-done)
		require.Equal(t, 49, inFlight)
		require.Len(t, requests, len(names))
	})
}
