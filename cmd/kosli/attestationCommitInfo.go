package main

import (
	"fmt"

	"github.com/kosli-dev/cli/internal/gitview"
	"github.com/spf13/pflag"
)

const commitRepoDesc = `The commit is read from the git repository at ^--repo-root^, which must be the repository's top-level directory.`

const commitDetailsDesc = `You can optionally redact some of the git commit data sent to Kosli using ^--redact-commit-info^.
To record repository information, all three of ^--repo-id^, ^--repo-url^, and ^--repository^ must be set together.
These are automatically set in GitHub Actions, GitLab CI, Bitbucket Pipelines, and Azure DevOps.
In other CI systems, set them explicitly to capture repository metadata.`

const commitDescription = `You can optionally associate the attestation to a git commit using ^--commit^.
` + commitRepoDesc + ` Without ^--commit^, no git repository is needed.
If ^--commit^ is only defaulted from CI and ^--repo-root^ is left at ^.^, a missing repository or commit
prints a warning and the attestation is sent without commit info.
Note that when the attestation is reported for an artifact that does not yet exist in Kosli, ^--commit^ is required to facilitate
binding the attestation to the right artifact.
Use ^--no-commit-info^ when the job that attests runs in a different repository from the one the trail belongs to:
the attestation is then sent without commit info and without the repository info defaulted from the CI environment.
` + commitDetailsDesc

const commitRequiredDesc = `This command always requires ^--commit^ (defaulted in some CIs) and access to the git repository containing it.
` + commitRepoDesc

func (o *CommonAttestationOptions) setGitInfo(payload *CommonAttestationPayload) error {
	if o.noCommitInfo {
		return o.setExplicitRepoInfo(payload)
	}
	if err := o.setCommitInfo(payload); err != nil {
		return err
	}

	var err error
	payload.GitRepoInfo, err = getGitRepoInfoFromEnvironment()
	if err != nil {
		logger.Warn("failed to get git repo info. %s", err.Error())
	}
	if err := validateRepoFlags(o.repoURL, o.repoProvider, o.explicit("repo-url")); err != nil {
		return err
	}
	overrides := repoInfoOverrides{
		id:           o.repoID,
		name:         o.repoName,
		url:          o.repoURL,
		provider:     o.repoProvider,
		nameExplicit: o.explicit("repository"),
	}
	payload.GitRepoInfo = mergeGitRepoInfo(payload.GitRepoInfo, overrides)
	return nil
}

func (o *CommonAttestationOptions) setCommitInfo(payload *CommonAttestationPayload) error {
	if o.commitSHA == "" {
		if o.commitRequiredFor != "" {
			return fmt.Errorf("no commit info is available, and the commit is required to %s. Pass --commit", o.commitRequiredFor)
		}
		return nil
	}
	var err error
	payload.Commit, err = commitInfoRequest{
		repoRoot:    o.srcRepoRoot,
		sha:         o.commitSHA,
		redacted:    o.redactedCommitInfo,
		flags:       o.flags,
		requiredFor: o.commitRequiredFor,
	}.resolve()
	return err
}

func (o *CommonAttestationOptions) setExplicitRepoInfo(payload *CommonAttestationPayload) error {
	if o.commitRequiredFor != "" {
		return fmt.Errorf("--no-commit-info cannot be used: the commit is required to %s", o.commitRequiredFor)
	}
	if o.explicit("commit") {
		return fmt.Errorf("--no-commit-info cannot be combined with --commit, whether passed as a flag or set through KOSLI_COMMIT or the config file")
	}
	var err error
	payload.GitRepoInfo, err = o.explicitGitRepoInfo()
	return err
}

type commitInfoRequest struct {
	repoRoot    string
	sha         string
	redacted    []string
	flags       *pflag.FlagSet
	requiredFor string
}

// lookup reads the commit info from the repository at repoRoot, or returns
// the error from opening it or resolving sha within it.
func (r commitInfoRequest) lookup() (*gitview.CommitInfo, error) {
	gv, err := gitview.New(r.repoRoot)
	if err != nil {
		return nil, err
	}
	return gv.GetCommitInfoFromCommitSHA(r.sha, false, r.redacted)
}

func (r commitInfoRequest) commitExplicit() bool {
	return r.flags != nil && r.flags.Changed("commit")
}

// repoRootExplicit is true only when --repo-root carries a value other than
// its "." default: bindFlags marks a config or env value as Changed even when
// it equals the default, and "." itself asks for nothing.
func (r commitInfoRequest) repoRootExplicit() bool {
	return r.flags != nil && r.flags.Changed("repo-root") && r.repoRoot != "."
}

// resolve returns nil, nil when the lookup fails but nothing was asked for
// explicitly and the command can do without the commit: a CI-defaulted
// --commit must not fail a job with no checked-out repository
// (kosli-dev/server#6094). An unresolvable commit, as in a shallow clone,
// deliberately takes the same route.
func (r commitInfoRequest) resolve() (*gitview.BasicCommitInfo, error) {
	commitInfo, err := r.lookup()
	if err == nil {
		return &commitInfo.BasicCommitInfo, nil
	}

	describedCommit := "--commit " + r.sha
	if !r.commitExplicit() {
		describedCommit += " (defaulted from the CI environment)"
	}
	switch {
	case r.requiredFor != "":
		return nil, fmt.Errorf("failed to get commit info for %s: %s. The commit is required to %s, so point --repo-root at a repository containing it", describedCommit, err, r.requiredFor)
	case r.commitExplicit() || r.repoRootExplicit():
		return nil, fmt.Errorf("failed to get commit info for %s: %s. Point --repo-root at a repository containing it", describedCommit, err)
	}
	logger.Warn("proceeding without commit info: %s could not be read: %s.", describedCommit, err)
	logger.Warn("Kosli binds an attestation reported before its artifact through this commit, so point --repo-root at a repository containing it if that binding is needed.")
	return nil, nil
}
