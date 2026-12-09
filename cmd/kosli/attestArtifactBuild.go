package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kosli-dev/cli/internal/buildexec"
)

// runBuild runs the build command, then fingerprints the artifact it built and
// records the build in the attestation's annotations.
func (o *attestArtifactOptions) runBuild(artifactName string, stdin io.Reader, stdout, stderr io.Writer) error {
	var before string
	// Only files: hashing a large directory twice would slow down every build.
	if o.fingerprintOptions.artifactType == "file" {
		before, _ = GetSha256Digest(artifactName, o.fingerprintOptions, logger)
	}

	result, err := buildexec.Run(context.Background(), o.buildCmd, []string{"KOSLI_SHIM_DISABLED=1"}, stdin, stdout, stderr)
	if err != nil {
		return &buildFailedError{code: result.ExitCode, err: err}
	}

	o.payload.Fingerprint, err = GetSha256Digest(artifactName, o.fingerprintOptions, logger)
	if err != nil {
		return &buildFailedError{
			code: 1,
			msg:  fmt.Sprintf("build command succeeded but artifact %s was not found: %v", artifactName, err),
			err:  err,
		}
	}
	// A warning only: reproducible builds legitimately rewrite identical bytes.
	if before != "" && before == o.payload.Fingerprint {
		logger.Warn("artifact %s was not modified by the build command", artifactName)
	}

	o.recordBuild(result.Duration)
	return nil
}

func (o *attestArtifactOptions) recordBuild(duration time.Duration) {
	secrets := strings.Split(os.Getenv("KOSLI_API_TOKEN"), ",")
	for _, destination := range artifactAttestationDestinations() {
		secrets = append(secrets, destination.token)
	}
	cmdline := maskSecrets(strings.Join(o.buildCmd, " "), os.Environ(), secrets...)
	o.annotations = addBuildAnnotations(o.annotations, cmdline, duration, o.recordBuildCommand)
}

var secretEnvNameRegexp = regexp.MustCompile(`(?i)(TOKEN|SECRET|PASS|KEY|CREDENTIAL|AUTH|PRIVATE|CERT|PAT\b)`)

// maskSecrets replaces, in cmdline, the values of environment variables whose
// names look secret, and every extra value, with "***".
func maskSecrets(cmdline string, environ []string, extra ...string) string {
	secrets := buildCommandSecrets(environ, extra)
	// Longest first, so a secret that contains another is masked whole.
	slices.SortFunc(secrets, func(a, b string) int { return len(b) - len(a) })
	for _, secret := range secrets {
		if secret != "" {
			cmdline = strings.ReplaceAll(cmdline, secret, "***")
		}
	}
	return cmdline
}

func buildCommandSecrets(environ, extra []string) []string {
	secrets := slices.Clone(extra)
	for _, entry := range environ {
		name, value, _ := strings.Cut(entry, "=")
		if len(value) >= 6 && secretEnvNameRegexp.MatchString(name) {
			secrets = append(secrets, value)
		}
	}
	return secrets
}

// addBuildAnnotations adds the build command and duration to annotations,
// keeping any value the user set for the same key.
func addBuildAnnotations(annotations map[string]string, cmdline string, duration time.Duration, recordCommand bool) map[string]string {
	if annotations == nil {
		annotations = map[string]string{}
	}
	derived := map[string]string{"build_duration_seconds": strconv.FormatFloat(duration.Seconds(), 'f', 1, 64)}
	if recordCommand {
		derived["build_command"] = cmdline
	}
	for key, value := range derived {
		if _, ok := annotations[key]; !ok {
			annotations[key] = value
		}
	}
	return annotations
}
