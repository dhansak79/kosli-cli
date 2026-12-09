package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/kosli-dev/cli/internal/digest"
	log "github.com/kosli-dev/cli/internal/logger"
	"github.com/spf13/cobra"
)

// GetSha256Digest calculates the sha256 digest of an artifact.
// Supported artifact types are: dir, file, docker
func GetSha256Digest(artifactName string, o *fingerprintOptions, logger *log.Logger) (string, error) {
	var err error
	var fingerprint string
	switch o.artifactType {
	case "file":
		fingerprint, err = digest.FileSha256(artifactName, logger)
	case "dir":
		fingerprint, err = digest.DirSha256(artifactName, o.excludePaths, logger)
	case "oci":
		fingerprint, err = digest.OciSha256(artifactName, o.registryUsername, o.registryPassword)
	case "docker":
		if o.registryUsername != "" {
			fingerprint, err = digest.OciSha256(artifactName, o.registryUsername, o.registryPassword)
		} else {
			fingerprint, err = digest.DockerImageSha256(artifactName)
		}
	default:
		return "", fmt.Errorf("%s is not a supported artifact type", o.artifactType)
	}

	logger.Debug("calculated fingerprint: %s for artifact: %s", fingerprint, artifactName)
	return fingerprint, err
}

// validateArtifactArg validates the artifact name or path argument
func (o *fingerprintOptions) validateArtifactArg(args artifactArguments, inputSha256 string, alwaysRequireArtifactName bool) error {
	if len(args) > 1 {
		return args.tooManyError()
	}
	if !args.hasName() {
		if alwaysRequireArtifactName {
			return fmt.Errorf("docker image name or file/dir path is required")
		}
		if inputSha256 == "" {
			return fmt.Errorf("docker image name or file/dir path is required when --fingerprint is not provided")
		}
	}
	if o.artifactType == "" && inputSha256 == "" {
		return fmt.Errorf("either --artifact-type or --fingerprint must be specified")
	}
	return validateOptionalFingerprint(inputSha256)
}

type artifactArguments []string

func (args artifactArguments) tooManyError() error {
	message := fmt.Sprintf(
		"only one argument (docker image name or file/dir path) is allowed.\nThe %d supplied arguments are: [%s]",
		len(args), strings.Join(args, ", "),
	)
	if slices.Contains(args, " ") {
		message += "\nArguments with a leading space are probably caused by a lone backslash that has a space after it."
	}
	return errors.New(message)
}

func (args artifactArguments) hasName() bool {
	return len(args) > 0 && args[0] != ""
}

func validateOptionalFingerprint(fingerprint string) error {
	if fingerprint == "" {
		return nil
	}
	return digest.ValidateDigest(fingerprint)
}

// validateAttestationArtifactArg validates the artifact name or path argument and fingerprint flag
func (o *fingerprintOptions) validateAttestationArtifactArg(args artifactArguments, inputSha256 string) error {
	if o.artifactType != "" && !args.hasName() {
		return fmt.Errorf("artifact name argument is required when --artifact-type is set")
	}
	if o.artifactType != "" || inputSha256 != "" {
		return validateOptionalFingerprint(inputSha256)
	}
	if len(args) > 0 {
		return fmt.Errorf("--artifact-type or --fingerprint must be specified when artifact name ('%s') argument is supplied.%s", args[0], BooleanArgsMessageLink(args))
	}
	return nil
}

// ValidateRegistryFlags validates that you provide all registry information necessary for
// remote digest.
func ValidateRegistryFlags(cmd *cobra.Command, o *fingerprintOptions) error {
	usernameSet := o.registryUsername != ""
	passwordSet := o.registryPassword != ""
	if !usernameSet && !passwordSet {
		return nil
	}
	if o.artifactType != "docker" && o.artifactType != "oci" {
		return ErrorBeforePrintingUsage(cmd, "--registry-username and --registry-password are only applicable when --artifact-type is 'docker' or 'oci'")
	}
	if usernameSet != passwordSet {
		return ErrorBeforePrintingUsage(cmd, "--registry-username and --registry-password must both be set")
	}
	return nil
}
