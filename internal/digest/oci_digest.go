package digest

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/go-containerregistry/pkg/name"
)

// credentialSource says which credentials a registry lookup may present.
//
// It is a typed choice rather than a caller-supplied OciLookup so that a lookup
// of a registry named by an untrusted source cannot be handed credential
// discovery by mistake.
type credentialSource int

const (
	// noCredentials presents nothing. It is the zero value deliberately, so a
	// lookup that forgets to say what it wants does not present host credentials.
	noCredentials credentialSource = iota
	// callerOrHostCredentials presents the caller's credentials when it supplied
	// any, and otherwise discovers them from the host's auth files
	// (~/.docker/config.json, ~/.config/containers/auth.json) and credential
	// helpers such as docker-credential-ecr-login, which is needed when Docker is
	// not installed or when using Podman with a private registry like ECR.
	callerOrHostCredentials
)

// lookupFor builds the registry lookup for a credential source.
func lookupFor(source credentialSource, registryUsername, registryPassword string) OciLookup {
	if source != callerOrHostCredentials {
		return OciLookup{}
	}
	if registryUsername != "" || registryPassword != "" {
		return OciLookup{Username: registryUsername, Password: registryPassword}
	}
	return OciLookup{DiscoverHostCredentials: true}
}

var (
	ociLookupOverrideMu sync.RWMutex
	ociLookupOverride   func(*OciLookup)
)

// SetOciLookupOverride applies fn to every subsequent OCI registry lookup and
// returns a function that restores the previous value. Tests only.
func SetOciLookupOverride(fn func(*OciLookup)) func() {
	ociLookupOverrideMu.Lock()
	old := ociLookupOverride
	ociLookupOverride = fn
	ociLookupOverrideMu.Unlock()
	return func() {
		ociLookupOverrideMu.Lock()
		ociLookupOverride = old
		ociLookupOverrideMu.Unlock()
	}
}

func applyOciLookupOverride(lookup *OciLookup) {
	ociLookupOverrideMu.RLock()
	fn := ociLookupOverride
	ociLookupOverrideMu.RUnlock()
	if fn != nil {
		fn(lookup)
	}
}

// OciSha256 gets the digest of a docker/OCI image from its registry, presenting
// the given credentials, or those the host holds when none are given.
func OciSha256(artifactName string, registryUsername string, registryPassword string) (string, error) {
	return ociSha256(artifactName, callerOrHostCredentials, registryUsername, registryPassword)
}

// OciSha256Anonymous gets the digest of a docker/OCI image from its registry
// without presenting any credential, so no credential the host happens to hold
// is offered to a registry the caller does not control.
func OciSha256Anonymous(artifactName string) (string, error) {
	return ociSha256(artifactName, noCredentials, "", "")
}

func ociSha256(artifactName string, source credentialSource, registryUsername, registryPassword string) (string, error) {
	imageName := fmt.Sprintf("//%s", artifactName)
	ctx := context.Background()
	lookup := lookupFor(source, registryUsername, registryPassword)
	applyOciLookupOverride(&lookup)

	ref, err := name.ParseReference(artifactName)
	if err != nil {
		if artifactName == " " {
			return "", fmt.Errorf("%w. The artifact name is '%s'. https://docs.kosli.com/faq/#pathimage-name-is-a-single-whitespace-character", err, artifactName)
		}
		return "", fmt.Errorf("failed to parse image reference for %s: %w", imageName, err)
	}

	remoteDigest, err := registryDigest(ctx, ref, lookup)
	if err != nil {
		return "", fmt.Errorf("failed to get digest for %s: %w", imageName, err)
	}

	fingerprint, err := Sha256Fingerprint(remoteDigest)
	if err != nil {
		return "", fmt.Errorf("registry reported a digest Kosli cannot use for %s: %w", imageName, err)
	}
	return fingerprint, nil
}
