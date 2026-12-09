package digest

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/kosli-dev/cli/internal/requests"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const stubImageDigest = "e15947432b813e8ffa90165da919953e2ce850bef511a0ad1287d7cb86de84b5"

func TestDockerImageSha256ReadsImageFromDaemon(t *testing.T) {
	daemon := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1.52/images/team/app:latest/json", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/v1.52/images/team/app:latest/json" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"RepoDigests": []string{"team/app@sha256:" + stubImageDigest},
		}))
	}))
	t.Cleanup(daemon.Close)
	t.Setenv("DOCKER_HOST", "tcp://"+strings.TrimPrefix(daemon.URL, "http://"))
	t.Setenv("DOCKER_CERT_PATH", "")
	t.Setenv("DOCKER_API_VERSION", "1.52")

	got, err := DockerImageSha256("team/app:latest")
	require.NoError(t, err)
	require.Equal(t, stubImageDigest, got)
	got, err = DockerImageSha256("")
	require.Error(t, err)
	require.Empty(t, got)
}

func TestDockerImageSha256ReportsInvalidDaemonAddress(t *testing.T) {
	t.Setenv("DOCKER_HOST", "missing-scheme")
	t.Setenv("DOCKER_CERT_PATH", "")

	got, err := DockerImageSha256("team/app:latest")
	require.ErrorContains(t, err, "unable to parse docker host")
	require.Empty(t, got)
}

func TestRemoteDockerImageSha256ReadsManifestDigest(t *testing.T) {
	registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v2/team/app/manifests/latest", r.URL.Path)
		assert.Equal(t, "Bearer fixture-token", r.Header.Get("Authorization"))
		assert.Equal(t, []string{
			"application/vnd.docker.distribution.manifest.list.v2+json",
			"application/vnd.docker.distribution.manifest.v2+json",
			"application/vnd.oci.image.index.v1+json",
			"application/vnd.oci.image.manifest.v1+json",
		}, strings.Split(r.Header.Get("Accept"), ", "))
		w.Header().Set("Docker-Content-Digest", "sha256:"+stubImageDigest)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(registry.Close)
	client, err := requests.NewKosliClient("", 0, false, logger.NewLogger(io.Discard, io.Discard, false))
	require.NoError(t, err)

	got, err := RemoteDockerImageSha256(client, RegistryManifestRequest{
		Endpoint:  registry.URL + "/v2",
		ImageName: "team/app",
		Tag:       "latest",
		Token:     "fixture-token",
	})
	require.NoError(t, err)
	require.Equal(t, stubImageDigest, got)
}

func TestRemoteDockerImageSha256ReportsManifestLookupErrors(t *testing.T) {
	registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, err := io.WriteString(w, `{"message":"manifest missing"}`)
		assert.NoError(t, err)
	}))
	t.Cleanup(registry.Close)
	client, err := requests.NewKosliClient("", 0, false, logger.NewLogger(io.Discard, io.Discard, false))
	require.NoError(t, err)

	manifest := RegistryManifestRequest{Endpoint: registry.URL + "/v2", ImageName: "team/app", Tag: "latest"}
	got, err := RemoteDockerImageSha256(client, manifest)
	require.EqualError(t, err, "failed to get docker digest from registry: manifest missing")
	require.Empty(t, got)
	manifest.Endpoint = "://"
	got, err = RemoteDockerImageSha256(client, manifest)
	require.ErrorContains(t, err, "failed to build registry URL")
	require.Empty(t, got)
}
