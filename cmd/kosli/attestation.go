package main

import (
	"github.com/kosli-dev/cli/internal/gitview"
	"github.com/spf13/pflag"
)

type CommonAttestationPayload struct {
	ArtifactFingerprint string                   `json:"artifact_fingerprint,omitempty"`
	Commit              *gitview.BasicCommitInfo `json:"git_commit_info,omitempty"`
	GitRepoInfo         *gitview.GitRepoInfo     `json:"repo_info,omitempty"`
	AttestationName     string                   `json:"attestation_name"`
	TargetArtifacts     []string                 `json:"target_artifacts,omitempty"`
	ExternalURLs        map[string]*URLInfo      `json:"external_urls,omitempty"`
	OriginURL           string                   `json:"origin_url,omitempty"`
	UserData            any                      `json:"user_data,omitempty"`
	Description         string                   `json:"description,omitempty"`
	Annotations         map[string]string        `json:"annotations,omitempty"`
	AttachmentUploadID  string                   `json:"attachment_upload_id,omitempty"`
}

func (p *CommonAttestationPayload) attestationName() string {
	return p.AttestationName
}

func (p *CommonAttestationPayload) setAttachmentUploadID(id string) {
	p.AttachmentUploadID = id
}

type CommonAttestationOptions struct {
	fingerprintOptions      *fingerprintOptions
	attestationNameTemplate string
	flowName                string
	trailName               string
	userDataFilePath        string
	attachments             []string
	commitSHA               string
	redactedCommitInfo      []string
	srcRepoRoot             string
	externalURLs            map[string]string
	externalFingerprints    map[string]string
	annotations             map[string]string
	repoID                  string
	repoName                string
	repoURL                 string
	repoProvider            string
	noCommitInfo            bool
	// flags lets run tell a passed flag from a defaulted one.
	flags *pflag.FlagSet
	// commitRequiredFor completes "the commit is required to ..."; empty when
	// commit info is optional.
	commitRequiredFor string
}

func (o *CommonAttestationOptions) run(args []string, payload *CommonAttestationPayload) error {
	if err := o.setAttestationTarget(args, payload); err != nil {
		return err
	}
	if err := o.setGitInfo(payload); err != nil {
		return err
	}
	return o.loadUserDataURLsAndAnnotations(payload)
}

func (o *CommonAttestationOptions) explicit(flag string) bool {
	return o.flags != nil && o.flags.Changed(flag)
}
