package azure

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/cloud"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/containers/azcontainerregistry"
	"github.com/kosli-dev/cli/internal/digest"
	"github.com/kosli-dev/cli/internal/logger"
)

// acrLoginServerSuffixes are the Azure Container Registry login-server suffixes
// for the public, China and US Government clouds. The Azure SDK publishes only
// the token audience per cloud, not the login-server suffix.
var acrLoginServerSuffixes = []string{".azurecr.io", ".azurecr.cn", ".azurecr.us"}

// isACRLoginServer reports whether domain is an Azure Container Registry login
// server, matching on a whole label so that "azurecr.io.example.com" is not one.
func isACRLoginServer(domain string) bool {
	h := strings.ToLower(domain)
	if hostWithoutPort, _, err := net.SplitHostPort(h); err == nil {
		h = hostWithoutPort
	}
	for _, suffix := range acrLoginServerSuffixes {
		if len(h) > len(suffix) && strings.HasSuffix(h, suffix) {
			return true
		}
	}
	return false
}

// acrImageFingerprint reads a fingerprint from Azure Container Registry using
// the Azure credential supplied to Kosli.
// clientOptions is nil in production; tests pass options carrying a transport
// pointed at a fake registry, so the arm is exercised without package-level state.
func (azureClient *AzureClient) acrImageFingerprint(plan fingerprintPlan, clientOptions *azcontainerregistry.ClientOptions, logger *logger.Logger) (string, error) {
	acrClient, err := azureClient.newACRClient(plan, clientOptions)
	if err != nil {
		return "", err
	}

	manifestRes, err := acrClient.GetManifest(context.TODO(), plan.repoPath, plan.tagOrDigest,
		&azcontainerregistry.ClientGetManifestOptions{Accept: to.Ptr("application/vnd.docker.distribution.manifest.v2+json")})
	if err != nil {
		return "", err
	}
	if manifestRes.ManifestData != nil {
		defer func() {
			if err := manifestRes.ManifestData.Close(); err != nil {
				logger.Warn("failed to close the manifest response for image %s: %v", plan.reference, err)
			}
		}()
	}
	if manifestRes.DockerContentDigest == nil {
		return "", fmt.Errorf("no digest returned for image [%s]", plan.reference)
	}

	fingerprint, err := digest.Sha256FingerprintFromDigest(*manifestRes.DockerContentDigest)
	if err != nil {
		return "", fmt.Errorf("registry reported a digest Kosli cannot use for image [%s]: %w", plan.reference, err)
	}

	logger.Debug("For image '%s' got fingerprint '%s' from ACR", plan.reference, fingerprint)

	return fingerprint, nil
}

func (azureClient *AzureClient) newACRClient(plan fingerprintPlan, options *azcontainerregistry.ClientOptions) (*azcontainerregistry.Client, error) {
	cfg, err := azureClient.Credentials.CloudConfiguration()
	if err != nil {
		return nil, err
	}

	var transport policy.Transporter
	if options != nil {
		transport = options.Transport
	}
	credentials, err := azureClient.acrCredential(cfg, transport)
	if err != nil {
		return nil, err
	}

	return azcontainerregistry.NewClient("https://"+plan.domain, credentials, acrOptionsForCloud(cfg, options))
}

// acrCredential is the client's own credential, so every image shares its
// token cache. A client not made by NewAzureClient has none and gets a new one.
func (azureClient *AzureClient) acrCredential(cfg cloud.Configuration, transport policy.Transporter) (azcore.TokenCredential, error) {
	if azureClient.credential != nil {
		return azureClient.credential, nil
	}
	return azureClient.Credentials.newCredential(cfg, transport)
}
