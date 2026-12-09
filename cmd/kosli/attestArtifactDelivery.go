package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/kosli-dev/cli/internal/requests"
)

type artifactAttestationDestination struct {
	host  string
	token string
	label string
}

// artifactAttestationDestinations pairs each host with its token. A build
// bypasses runMultiHost so it can run once before the attestation is sent to
// each destination.
func artifactAttestationDestinations() []artifactAttestationDestination {
	hosts, tokens := strings.Split(global.Host, ","), strings.Split(global.ApiToken, ",")
	if !hasMultipleHosts(hosts, tokens) {
		return []artifactAttestationDestination{{host: global.Host, token: global.ApiToken}}
	}

	destinations := make([]artifactAttestationDestination, 0, len(hosts))
	for i, host := range hosts {
		destinations = append(destinations, artifactAttestationDestination{
			host: host, token: tokens[i], label: "[" + host + "] ",
		})
	}
	return destinations
}

func (o *attestArtifactOptions) sendAttestations() error {
	destinations := artifactAttestationDestinations()
	if len(destinations) == 1 {
		return o.sendAttestation(destinations[0], true)
	}

	var failures []string
	for i, destination := range destinations {
		kosliClient.SetUsageHeaders(destination.host, o.usageHeaders)
		if err := o.sendAttestation(destination, i == 0); err != nil {
			failures = append(failures, fmt.Sprintf("[%s]\n%s", destination.host, err))
		}
	}
	if len(failures) > 0 {
		return errors.New(strings.Join(failures, "\n"))
	}
	return nil
}

func (o *attestArtifactOptions) sendAttestation(destination artifactAttestationDestination, primary bool) error {
	// Check each token here because the root command sees the whole token list.
	dryRun := global.DryRun || destination.token == "DRY_RUN"
	err := o.attestTo(destination, dryRun)
	if err != nil {
		if !o.shouldWarnAfterBuild(err) {
			return err
		}
		logger.Warn("%sthe build succeeded but the attestation was not recorded: %s", destination.label, err)
		return nil
	}
	if dryRun {
		return nil
	}

	// Like runMultiHost, only the primary host's output is shown without --debug.
	if primary {
		logger.Info("artifact %s was attested with fingerprint: %s", o.payload.Filename, o.payload.Fingerprint)
	} else {
		logger.Debug("%sartifact %s was attested with fingerprint: %s", destination.label, o.payload.Filename, o.payload.Fingerprint)
	}
	return nil
}

func (o *attestArtifactOptions) shouldWarnAfterBuild(err error) bool {
	// A build command, if given, has already succeeded at this point.
	return len(o.buildCmd) > 0 && !o.failOnAttestError && !isSetupError(err)
}

func (o *attestArtifactOptions) attestTo(destination artifactAttestationDestination, dryRun bool) error {
	url, err := url.JoinPath(destination.host, "api/v2/artifacts", global.Org, o.flowName)
	if err != nil {
		return err
	}
	_, err = kosliClient.Do(&requests.RequestParams{
		Method:  http.MethodPost,
		URL:     url,
		Payload: o.payload,
		DryRun:  dryRun,
		Token:   destination.token,
	})
	return err
}

// isSetupError reports a 4xx response other than 429, such as an invalid token
// or an unknown flow: a mistake that persists until fixed, not an outage.
// Responses the client retries (5xx, 429, 409) arrive as a plain error once
// it gives up, so they are not APIErrors here.
func isSetupError(err error) bool {
	var apiErr *requests.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	return apiErr.StatusCode >= 400 && apiErr.StatusCode < 500 && apiErr.StatusCode != http.StatusTooManyRequests
}
