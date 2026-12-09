package main

import (
	"path/filepath"

	"github.com/kosli-dev/cli/internal/gitview"
)

type AttestArtifactPayload struct {
	Fingerprint   string                   `json:"fingerprint"`
	Filename      string                   `json:"filename"`
	GitCommit     string                   `json:"git_commit"`
	GitCommitInfo *gitview.BasicCommitInfo `json:"git_commit_info"`
	GitRepoInfo   *gitview.GitRepoInfo     `json:"repo_info,omitempty"`
	BuildUrl      string                   `json:"build_url"`
	CommitUrl     string                   `json:"commit_url"`
	RepoUrl       string                   `json:"repo_url"`
	Name          string                   `json:"template_reference_name"`
	TrailName     string                   `json:"trail_name"`
	ExternalURLs  map[string]*URLInfo      `json:"external_urls,omitempty"`
	Annotations   map[string]string        `json:"annotations,omitempty"`
}

func (o *attestArtifactOptions) preparePayload(args []string) error {
	o.payload.Filename = o.artifactFilename(args)

	var err error
	o.payload.ExternalURLs, err = processExternalURLs(o.externalURLs, o.externalFingerprints)
	if err != nil {
		return err
	}

	o.payload.Annotations, err = processAnnotations(o.annotations)
	if err != nil {
		return err
	}

	if o.payload.Fingerprint == "" {
		o.payload.Fingerprint, err = GetSha256Digest(args[0], o.fingerprintOptions, logger)
		if err != nil {
			return err
		}
	}

	return o.loadGitInfo()
}

func (o *attestArtifactOptions) artifactFilename(args []string) string {
	if o.displayName != "" {
		return o.displayName
	}
	if o.fingerprintOptions.artifactType == "dir" || o.fingerprintOptions.artifactType == "file" {
		return filepath.Base(args[0])
	}
	return args[0]
}

func (o *attestArtifactOptions) loadGitInfo() error {
	gitView, err := gitview.New(o.srcRepoRoot)
	if err != nil {
		return err
	}

	commitInfo, err := gitView.GetCommitInfoFromCommitSHA(o.gitReference, false, o.redactedCommitInfo)
	if err != nil {
		return err
	}
	o.payload.GitRepoInfo, err = getGitRepoInfoFromEnvironment()
	if err != nil {
		logger.Warn("failed to get git repo info. %s", err.Error())
	}
	o.payload.GitRepoInfo = mergeGitRepoInfo(o.payload.GitRepoInfo, repoInfoOverrides{
		id:           o.repoID,
		name:         o.repoName,
		url:          o.repoURL,
		provider:     o.repoProvider,
		nameExplicit: o.repoNameExplicit,
	})
	o.payload.GitCommit = commitInfo.Sha1
	o.payload.GitCommitInfo = &commitInfo.BasicCommitInfo

	o.payload.RepoUrl, err = gitView.RepoURL()
	if err != nil {
		logger.Warn("Repo URL will not be reported, %s", err.Error())
	}
	return nil
}
