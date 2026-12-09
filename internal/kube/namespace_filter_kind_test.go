package kube

import (
	"slices"

	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

type namespaceFilterCase struct {
	name         string
	namespaces   []string
	filter       *filters.ResourceFilterOptions
	expectError  bool
	want         []string
	wantFiltered []string
}

func (suite *KubeTestSuite) TestFilterNamespaces() {
	for _, tc := range namespaceFilterCases() {
		suite.Run(tc.name, func() {
			suite.checkNamespaceFilter(tc)
		})
	}
}

func namespaceFilterCases() []namespaceFilterCase {
	// AfterTest asks for deletion, but a namespace can linger in Terminating.
	// Use a filter- prefix to avoid recreating names used by other test methods.
	return []namespaceFilterCase{
		{
			// Creates no namespaces: the invalid pattern is reported as soon as filtering
			// reaches it, and the cluster's own namespaces (default, kube-system, ...)
			// are enough to reach it. Any created here would be a create and a delete
			// against a real cluster for nothing.
			name: "invalid regex patterns return error",
			filter: &filters.ResourceFilterOptions{
				IncludeNamesRegex: []string{"["},
			},
			expectError: true,
		},
		{
			name:       "namespaces matching the include regex patterns are returned",
			namespaces: []string{"filter-inc-a1", "filter-inc-a2", "filter-inc-b1"},
			filter: &filters.ResourceFilterOptions{
				IncludeNamesRegex: []string{"^filter-inc-a.*$"},
			},
			want: []string{"filter-inc-a1", "filter-inc-a2"},
		},
		{
			name:       "namespaces matching the exclude regex patterns are filtered out",
			namespaces: []string{"filter-exc-a1", "filter-exc-a2", "filter-exc-b1"},
			filter: &filters.ResourceFilterOptions{
				ExcludeNamesRegex: []string{"^filter-exc-a.*$"},
			},
			wantFiltered: []string{"filter-exc-a1", "filter-exc-a2"},
		},
		{
			// An invalid pattern is only reported once matching a name reaches it, and a
			// name listed in ExcludeNames is settled before that. On this path the
			// short-circuit never saves the snapshot though: the cluster's own
			// namespaces (default, kube-system, ...) are not in ExcludeNames, so one of
			// them always reaches the pattern.
			name:       "an invalid exclude pattern is reported despite the excluded literal name",
			namespaces: []string{"filter-lazy-a1"},
			filter: &filters.ResourceFilterOptions{
				ExcludeNames:      []string{"filter-lazy-a1"},
				ExcludeNamesRegex: []string{"["},
			},
			expectError: true,
		},
	}
}

func (suite *KubeTestSuite) checkNamespaceFilter(tc namespaceFilterCase) {
	for _, ns := range tc.namespaces {
		suite.createNamespace(ns)
	}
	result, err := suite.clientset.filterNamespaces(tc.filter, logger.NewStandardLogger())
	if tc.expectError {
		require.Error(suite.T(), err, "error was expected but got none.")
		return
	}
	require.NoErrorf(suite.T(), err, "error was NOT expected but got: %v.", err)
	if len(tc.wantFiltered) > 0 {
		suite.assertExcludedNamespaces(tc, result)
		return
	}
	suite.assertNamespacesInClusterOrder(tc.want, result)
}

func (suite *KubeTestSuite) assertExcludedNamespaces(tc namespaceFilterCase, result []string) {
	// Every created namespace not marked for exclusion must survive.
	survivors := []string{}
	for _, ns := range tc.namespaces {
		if !slices.Contains(tc.wantFiltered, ns) {
			survivors = append(survivors, ns)
		}
	}
	require.Subset(suite.T(), result, survivors,
		"TestFilterNamespaces: %v should contain every non-excluded namespace %v", result, survivors)
	for _, ns := range tc.wantFiltered {
		require.NotContains(suite.T(), result, ns,
			"TestFilterNamespaces: %s should have been filtered out of %v", ns, result)
	}
}

func (suite *KubeTestSuite) assertNamespacesInClusterOrder(want, result []string) {
	// filterNamespaces preserves the order the cluster listed, which the former
	// goroutine-per-namespace fan-out could not guarantee.
	nsList, err := suite.clientset.GetClusterNamespaces()
	require.NoErrorf(suite.T(), err, "error listing cluster namespaces")
	wantInClusterOrder := []string{}
	for _, ns := range nsList {
		if slices.Contains(want, ns.Name) {
			wantInClusterOrder = append(wantInClusterOrder, ns.Name)
		}
	}
	require.ElementsMatch(suite.T(), want, wantInClusterOrder,
		"TestFilterNamespaces: %v missing from the cluster listing, the ordering assertion would be vacuous", want)
	require.Equal(suite.T(), wantInClusterOrder, result, "TestFilterNamespaces: got %v -- want %v", result, wantInClusterOrder)
}
