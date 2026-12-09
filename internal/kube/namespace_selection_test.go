package kube

import (
	"bytes"
	"io"
	"testing"

	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

func TestSelectNamespaces(t *testing.T) {
	const warning = "the include/exclude filters left out all 3 namespaces in the cluster"
	cluster := []string{"default", "kube-system", "prod"}

	t.Run("keeps the namespaces the filter includes, in cluster order", func(t *testing.T) {
		filter := &filters.ResourceFilterOptions{ExcludeNamesRegex: []string{"^kube-"}}
		got, err := selectNamespaces(cluster, filter, logger.NewStandardLogger())
		require.NoError(t, err)
		require.Equal(t, []string{"default", "prod"}, got)
	})

	t.Run("warns when the filter leaves out every namespace", func(t *testing.T) {
		var warnings bytes.Buffer
		filter := &filters.ResourceFilterOptions{IncludeNamesRegex: []string{"^prdo"}}
		got, err := selectNamespaces(cluster, filter, logger.NewLogger(io.Discard, &warnings, false))
		require.NoError(t, err)
		require.Empty(t, got)
		require.Contains(t, warnings.String(), warning)
	})

	t.Run("no warning when the filter keeps a namespace", func(t *testing.T) {
		var warnings bytes.Buffer
		filter := &filters.ResourceFilterOptions{IncludeNamesRegex: []string{"^prod"}}
		_, err := selectNamespaces(cluster, filter, logger.NewLogger(io.Discard, &warnings, false))
		require.NoError(t, err)
		require.Empty(t, warnings.String())
	})
}
