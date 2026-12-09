package azure

import (
	"fmt"

	armappservice "github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appservice/armappservice/v2"
	"github.com/distribution/reference"
	"github.com/kosli-dev/cli/internal/digest"
	"github.com/kosli-dev/cli/internal/logger"
)

func warnAboutDigestsSource(digestsSource string, logger *logger.Logger) {
	if digestsSource != "logs" {
		return
	}
	logger.Warn("--digests-source logs reads each app's image digest from its docker log, which the running container can also write to; a compromised container may misreport its image. Prefer --digests-source acr where the registry allows it")
}

func (azureClient *AzureClient) fingerprintDockerService(app *armappservice.Site, logger *logger.Logger, imageName string) (AppData, error) {
	var fingerprint string
	var startedAt int64
	var err error

	source := "logs"
	if azureClient.Credentials.DigestsSource == "acr" {
		source = "acr"
		// The registry may no longer have an image that is still deployed.
		fingerprint, err = azureClient.GetImageFingerprint(imageName, logger)
	} else {
		fingerprint, startedAt, err = azureClient.imageFingerprintFromLogs(app, imageName, logger)
	}
	if err != nil {
		return AppData{}, err
	}

	logger.Debug("For app %s found: image=%s, fingerprint=%s, startedAt=%d", *app.Name, imageName, fingerprint, startedAt)

	return AppData{
		AppName:       *app.Name,
		AppKind:       *app.Kind,
		DigestsSource: source,
		Digests:       map[string]string{imageName: fingerprint},
		StartedAt:     startedAt,
	}, nil
}

func (azureClient *AzureClient) imageFingerprintFromLogs(app *armappservice.Site, imageName string, logger *logger.Logger) (string, int64, error) {
	fetchLogs := azureClient.dockerLogsForApp
	if fetchLogs == nil {
		fetchLogs = azureClient.GetDockerLogsForApp
	}
	logs, err := fetchLogs(*app.Name, logger)
	if err != nil {
		return "", 0, err
	}

	fingerprint, startedAt := extractImageFingerprintAndStartedTimestampFromLogs(logs, *app.Name, imageName, logger)
	if fingerprint == "" {
		logger.Warn("no platform-written image digest found in the docker log for app [%s]; it is reported without a fingerprint. The container may not have started within the log window, or the platform may log its start differently for this app kind; --digests-source acr reads the digest from the registry instead", *app.Name)
	}
	return fingerprint, startedAt, nil
}

// fingerprintPlan is how one image reference will be resolved. It is decided
// before anything is contacted, so a test can assert every value that crosses
// the boundary rather than only which resolver ran.
type fingerprintPlan struct {
	// domain is the registry the reference names, as the parser reports it.
	domain string
	// reference is the canonical form handed to a resolver. Classification and
	// resolution use this same value, so they cannot disagree about the host.
	reference string
	// repoPath and tagOrDigest address the manifest on the ACR arm.
	repoPath    string
	tagOrDigest string
	// pinnedFingerprint is the sha256 hex a digest-pinned reference claims, or
	// empty when the reference is not pinned.
	pinnedFingerprint string
}

// planImageFingerprint decides how an App Service image reference is resolved.
//
// The reference is parsed with the same normalising parser the registry clients
// use rather than being split by hand, because a hand-rolled split can be talked
// into disagreeing with the client about which host it named:
// "reg.azurecr.io:443@attacker.example/repo:tag" passes a suffix check on the
// registry component but resolves to attacker.example as a URL. The parser
// rejects it.
//
// Only an Azure Container Registry login server gets the Azure credential, so
// the domain this reports is what keeps that credential away from a registry
// named in an app's own configuration.
func planImageFingerprint(imageName string) (fingerprintPlan, error) {
	named, err := reference.ParseNormalizedNamed(imageName)
	if err != nil {
		return fingerprintPlan{}, fmt.Errorf("failed to parse the image name [%s]: %w", imageName, err)
	}

	if digested, ok := named.(reference.Digested); ok {
		return pinnedImagePlan(imageName, named, digested)
	}
	named = reference.TagNameOnly(named)
	tagged, ok := named.(reference.Tagged)
	if !ok {
		return fingerprintPlan{}, fmt.Errorf("image [%s] names neither a tag nor a digest", imageName)
	}
	plan := imagePlan(named)
	plan.tagOrDigest = tagged.Tag()
	return plan, nil
}

func pinnedImagePlan(imageName string, named reference.Named, digested reference.Digested) (fingerprintPlan, error) {
	// Reject unsupported algorithms before making a request.
	sha, err := digest.Sha256Fingerprint(digested.Digest())
	if err != nil {
		return fingerprintPlan{}, fmt.Errorf("image [%s] is pinned to a digest Kosli cannot use: %w", imageName, err)
	}
	// The digest is authoritative when a reference also carries a tag.
	normalized, err := reference.WithDigest(reference.TrimNamed(named), digested.Digest())
	if err != nil {
		return fingerprintPlan{}, fmt.Errorf("failed to normalise the image name [%s]: %w", imageName, err)
	}
	plan := imagePlan(normalized)
	plan.tagOrDigest = digested.Digest().String()
	plan.pinnedFingerprint = sha
	return plan, nil
}

func imagePlan(named reference.Named) fingerprintPlan {
	return fingerprintPlan{
		domain:    reference.Domain(named),
		repoPath:  reference.Path(named),
		reference: named.String(),
	}
}

// GetImageFingerprint resolves the fingerprint of a container image referenced
// by a Web App. The registry comes from the app's own configuration, which
// anyone with write access to that app controls, so the Azure credential is
// attached only for an Azure Container Registry login server.
func (azureClient *AzureClient) GetImageFingerprint(imageName string, logger *logger.Logger) (string, error) {
	plan, err := planImageFingerprint(imageName)
	if err != nil {
		return "", err
	}

	var fingerprint string
	if isACRLoginServer(plan.domain) {
		fingerprint, err = azureClient.acrImageFingerprint(plan, azureClient.acrClientOptions, logger)
	} else {
		fingerprint, err = anonymousImageFingerprint(plan, logger)
	}
	if err != nil {
		return "", err
	}

	// A pinned reference is a claim about which image is deployed, and neither
	// resolver checks the digest it is given against the one it gets back, so
	// hold the registry to it here.
	if plan.pinnedFingerprint != "" && fingerprint != plan.pinnedFingerprint {
		return "", fmt.Errorf("image [%s] is pinned to digest sha256:%s but [%s] reported sha256:%s", plan.reference, plan.pinnedFingerprint, plan.domain, fingerprint)
	}

	return fingerprint, nil
}

// anonymousFingerprint resolves a fingerprint with no credential presented. It
// is a variable so tests can assert the reference the resolver is handed.
var anonymousFingerprint = digest.OciSha256Anonymous

// anonymousImageFingerprint reads a fingerprint from a registry outside Azure
// Container Registry, presenting no credential.
func anonymousImageFingerprint(plan fingerprintPlan, logger *logger.Logger) (string, error) {
	fingerprint, err := anonymousFingerprint(plan.reference)
	if err != nil {
		return "", fmt.Errorf("failed to get the fingerprint of image [%s] from [%s]: %w. Azure credentials are only sent to Azure Container Registry; use --digests-source logs for this app", plan.reference, plan.domain, err)
	}

	logger.Debug("For image '%s' got fingerprint '%s' from '%s' with no credentials", plan.reference, fingerprint, plan.domain)

	return fingerprint, nil
}
