package requests

import (
	"testing"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

func TestNewKosliClient(t *testing.T) {
	cases := []struct {
		name       string
		proxy      string
		maxRetries int
		debug      bool
	}{
		{name: "with debug output", maxRetries: 1, debug: true},
		{name: "with three retries", maxRetries: 3},
		{name: "with a proxy", proxy: "http://192.0.2.1:8001"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, err := NewKosliClient(tc.proxy, tc.maxRetries, tc.debug, logger.NewStandardLogger())
			require.NoError(t, err)
			require.NotNil(t, client)
			require.Equal(t, tc.maxRetries, client.MaxAPIRetries)
			require.Equal(t, tc.debug, client.Debug)
		})
	}
}

func TestNewKosliClientRejectsAnInvalidProxyURL(t *testing.T) {
	_, err := NewKosliClient("http://:foo.com", 0, false, logger.NewStandardLogger())
	require.Error(t, err)
}
