package main

import (
	"fmt"
	"regexp"
	"strings"
)

type URLInfo struct {
	Href        string `json:"href"`
	Fingerprint string `json:"fingerprint,omitempty"`
}

func (o *CommonAttestationOptions) setAttestationTarget(args []string, payload *CommonAttestationPayload) error {
	targetOrName, name, err := parseAttestationNameTemplate(o.attestationNameTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse attestation name: %s", err)
	}
	if name != "" {
		payload.TargetArtifacts = []string{targetOrName}
		payload.AttestationName = name
	} else {
		payload.AttestationName = targetOrName
	}

	if o.fingerprintOptions.artifactType == "" {
		return nil
	}
	payload.ArtifactFingerprint, err = GetSha256Digest(args[0], o.fingerprintOptions, logger)
	if err != nil {
		return fmt.Errorf("failed to calculate artifact fingerprint: %s", err)
	}
	return nil
}

func (o *CommonAttestationOptions) loadUserDataURLsAndAnnotations(payload *CommonAttestationPayload) error {
	var err error
	payload.UserData, err = LoadJsonData(o.userDataFilePath)
	if err != nil {
		return fmt.Errorf("failed to load user data. %s", err)
	}

	// process external urls
	payload.ExternalURLs, err = processExternalURLs(o.externalURLs, o.externalFingerprints)
	if err != nil {
		return err
	}

	// process annotations
	payload.Annotations, err = processAnnotations(o.annotations)
	return err
}

// annotationKeyRegexp is compiled once, so processAnnotations does not re-compile a
// constant pattern for every annotation key it checks.
var annotationKeyRegexp = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

func processAnnotations(annotations map[string]string) (map[string]string, error) {
	for label := range annotations {
		if !annotationKeyRegexp.MatchString(label) {
			return nil, fmt.Errorf("--annotate flag should be in the format key=value. Invalid key: '%s'. Key can only contain [A-Za-z0-9_]", label)
		}
	}
	return annotations, nil
}

func processExternalURLs(externalURLs, externalFingerprints map[string]string) (map[string]*URLInfo, error) {
	processedExternalURLs := make(map[string]*URLInfo)
	if len(externalFingerprints) > len(externalURLs) {
		return processedExternalURLs, fmt.Errorf("--external-fingerprints have labels that don't have a URL in --external-url")
	}

	for label, url := range externalURLs {
		processedExternalURLs[label] = &URLInfo{Href: url}
	}
	for label, fingerprint := range externalFingerprints {
		if urlInfo, exists := processedExternalURLs[label]; exists {
			urlInfo.Fingerprint = fingerprint
		} else {
			return processedExternalURLs, fmt.Errorf("%s in --external-fingerprint does not match any labels in --external-url", label)
		}
	}
	return processedExternalURLs, nil
}

func parseAttestationNameTemplate(template string) (string, string, error) {
	p1, p2, found := strings.Cut(template, ".")
	// No dot: treat the whole string as the attestation name
	if !found {
		return template, "", nil
	}
	// Reject empty sides (e.g. ".foo", "foo.") or multiple dots (e.g. "foo.bar.baz")
	switch {
	case p1 == "", p2 == "", strings.Contains(p2, "."):
		return "", "", fmt.Errorf("invalid attestation name format: %s", template)
	}
	return p1, p2, nil
}
