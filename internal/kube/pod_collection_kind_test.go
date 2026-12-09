package kube

import (
	"fmt"
	"time"

	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
)

type comparablePodData struct {
	podName   string
	namespace string
	digests   map[string]string
}

type podCollectionCase struct {
	name                 string
	namespaces           []string
	filter               *filters.ResourceFilterOptions
	pods                 map[string][]*corev1.Pod
	want                 []*comparablePodData
	wantSubset           []*comparablePodData
	wantMinimumPods      int
	wantAbsentNamespaces []string
}

func (suite *KubeTestSuite) TestGetPodsData() {
	for _, tc := range suite.podCollectionCases() {
		suite.Run(tc.name, func() {
			suite.checkPodCollection(tc)
		})
	}
}

func (suite *KubeTestSuite) podCollectionCases() []podCollectionCase {
	nginxDigests := map[string]string{
		"docker.io/library/nginx:1.21.3": "644a70516a26004c97d0d85c7fe1d0c3a67ea8ab7ddf4aff193d9f301670cf36",
	}
	return []podCollectionCase{
		{
			name:       "an empty namespace has nothing to report.",
			namespaces: []string{"empty-ns"},
			filter: &filters.ResourceFilterOptions{
				IncludeNamesRegex: []string{"^empty-ns$"},
			},
			want: []*comparablePodData{},
		},
		{
			name:       "a namespace with one pod reports one pod data.",
			namespaces: []string{"ns1"},
			pods: map[string][]*corev1.Pod{
				"ns1": {suite.getPodPayload("pod1", []string{"nginx:1.21.3"})},
			},
			filter: &filters.ResourceFilterOptions{
				IncludeNamesRegex: []string{"^ns1$"},
			},
			want: []*comparablePodData{
				{
					podName:   "pod1",
					namespace: "ns1",
					digests:   nginxDigests,
				},
			},
		},
		{
			name:       "excluding a namespace works.",
			namespaces: []string{"ns2", "ns3"},
			filter: &filters.ResourceFilterOptions{
				ExcludeNamesRegex: []string{"^ns3$"},
			},
			pods: map[string][]*corev1.Pod{
				"ns2": {suite.getPodPayload("nginx1", []string{"nginx:1.21.3"})},
				"ns3": {suite.getPodPayload("nginx2", []string{"nginx:1.21.0"})},
			},
			wantAbsentNamespaces: []string{"ns3"},
			wantSubset: []*comparablePodData{
				{
					podName:   "nginx1",
					namespace: "ns2",
					digests:   nginxDigests,
				},
			},
		},
		{
			name:       "not excluding nor including namespaces reports all cluster pods.",
			namespaces: []string{"ns4"},
			pods: map[string][]*corev1.Pod{
				"ns4": {suite.getPodPayload("nginx1", []string{"nginx:1.21.3"})},
			},
			filter: &filters.ResourceFilterOptions{},
			wantSubset: []*comparablePodData{
				{
					podName:   "nginx1",
					namespace: "ns4",
					digests:   nginxDigests,
				},
			},
			wantMinimumPods: 2,
		},
	}
}

func (suite *KubeTestSuite) checkPodCollection(tc podCollectionCase) {
	for _, ns := range tc.namespaces {
		suite.createNamespace(ns)
	}
	for ns, pods := range tc.pods {
		for _, pod := range pods {
			suite.createPod(ns, pod)
		}
	}

	podsData, err := suite.clientset.GetPodsData(tc.filter, logger.NewStandardLogger())
	require.NoErrorf(suite.T(), err, "error getting pods data for test %s", tc.name)
	actual := []*comparablePodData{}
	for _, pd := range podsData {
		actual = append(actual, &comparablePodData{
			podName:   pd.PodName,
			namespace: pd.Namespace,
			digests:   pd.Digests,
		})
	}
	suite.assertPodCollection(tc, actual)
}

func (suite *KubeTestSuite) assertPodCollection(tc podCollectionCase, actual []*comparablePodData) {
	if len(tc.want) > 0 {
		require.Equal(suite.T(), tc.want, actual, fmt.Sprintf("want: %v -- got: %v", tc.want, actual))
	} else if len(tc.wantSubset) > 0 {
		require.Subset(suite.T(), actual, tc.wantSubset)
		require.GreaterOrEqual(suite.T(), len(actual), tc.wantMinimumPods)
	}
	for _, pd := range actual {
		require.NotContains(suite.T(), tc.wantAbsentNamespaces, pd.namespace)
	}
}

func (suite *KubeTestSuite) TestGetPodsDataWithThrottling() {
	// Create enough namespaces to exercise API throttling while listing their pods.
	for i := 0; i < 200; i++ {
		suite.createNamespace(fmt.Sprintf("ns-%d", i))
	}
	// Get pods data with timeout check
	startTime := time.Now()
	_, err := suite.clientset.GetPodsData(&filters.ResourceFilterOptions{IncludeNamesRegex: []string{"^ns-.*"}}, logger.NewStandardLogger())
	duration := time.Since(startTime)
	require.NoErrorf(suite.T(), err, "error getting pods data for test GetPodsDataWithThrottling")
	require.LessOrEqual(suite.T(), duration, 5*time.Second, "GetPodsData should complete within 5 seconds, but took %v", duration)
}
