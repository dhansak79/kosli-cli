package digest

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/kosli-dev/cli/internal/requests"
)

// RegistryManifestRequest identifies a manifest to fetch from a registry.
type RegistryManifestRequest struct {
	Endpoint  string
	ImageName string
	Tag       string
	Token     string
}

const acceptedManifestTypes = "application/vnd.docker.distribution.manifest.list.v2+json, " +
	"application/vnd.docker.distribution.manifest.v2+json, " +
	"application/vnd.oci.image.index.v1+json, " +
	"application/vnd.oci.image.manifest.v1+json"

// RemoteDockerImageSha256 returns a sha256 digest of a docker image by reading
// it from a remote registry. The Accept header advertises every manifest
// media type the OCI Distribution spec defines — Docker single-arch, Docker
// multi-arch ("fat") manifest list, OCI single-arch, and OCI multi-arch
// index — and lets the registry pick the best match in one round trip. The
// canonical sha256 is read from the response's Docker-Content-Digest header,
// which reflects whatever manifest was actually returned.
//
// Callers pass a reusable *requests.Client so a single connection pool can
// be reused across many manifest lookups (e.g. when resolving digests for
// every artifact in a Cloud Run snapshot).

func RemoteDockerImageSha256(client *requests.Client, manifest RegistryManifestRequest) (string, error) {
	manifestURL, err := url.JoinPath(manifest.Endpoint, manifest.ImageName, "manifests", manifest.Tag)
	if err != nil {
		return "", fmt.Errorf("failed to build registry URL: %v", err)
	}

	res, err := client.Do(&requests.RequestParams{
		Method:            http.MethodGet,
		URL:               manifestURL,
		Token:             manifest.Token,
		AdditionalHeaders: map[string]string{"Accept": acceptedManifestTypes},
	})
	if err != nil {
		return "", fmt.Errorf("failed to get docker digest from registry: %v", err)
	}
	digestHeader := res.Resp.Header.Get("docker-content-digest")
	return strings.TrimPrefix(digestHeader, "sha256:"), nil
}
