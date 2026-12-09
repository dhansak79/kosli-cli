package main

import (
	"cmp"
	"fmt"
	"net/url"
	"strings"

	"github.com/kosli-dev/cli/internal/gitview"
)

type repoInfoOverrides struct {
	id           string
	name         string
	url          string
	provider     string
	nameExplicit bool
}

// explicitGitRepoInfo builds the repo info from the repo flags that were
// passed, leaving out any the CI environment only defaulted: those describe
// the repository the job runs in.
func (o *CommonAttestationOptions) explicitGitRepoInfo() (*gitview.GitRepoInfo, error) {
	passed := func(flag, value string) string {
		if o.explicit(flag) {
			return value
		}
		return ""
	}
	overrides := repoInfoOverrides{
		id:       passed("repo-id", o.repoID),
		name:     passed("repository", o.repoName),
		url:      passed("repo-url", o.repoURL),
		provider: passed("repo-provider", o.repoProvider),
	}
	if overrides == (repoInfoOverrides{}) {
		return nil, nil
	}
	if err := validateRepoFlags(overrides.url, overrides.provider, true); err != nil {
		return nil, err
	}
	overrides.nameExplicit = true
	return mergeGitRepoInfo(nil, overrides), nil
}

// mergeGitRepoInfo applies overrides onto base (which may be nil) and
// returns nil if ID, Name, or URL is still empty after merging, so that the
// field is omitted from the JSON payload.
func mergeGitRepoInfo(base *gitview.GitRepoInfo, overrides repoInfoOverrides) *gitview.GitRepoInfo {
	if base == nil {
		base = &gitview.GitRepoInfo{}
	}
	base.ID = cmp.Or(overrides.id, base.ID)
	base.URL = cmp.Or(overrides.url, base.URL)
	base.Provider = cmp.Or(overrides.provider, base.Provider)
	overrides.applyName(base)

	switch {
	case base.ID == "", base.Name == "", base.URL == "":
		logger.Warn("Repo information will not be reported as ID, Name and URL are required.")
		return nil
	}
	return base
}

// A short --repository default must preserve the fuller name detected by CI.
// An explicit --repository can point at a different repo, so clear any
// CI-detected namespace and additional info that describe the old one.
func (overrides repoInfoOverrides) applyName(base *gitview.GitRepoInfo) {
	if overrides.name == "" {
		return
	}
	if overrides.nameExplicit {
		base.Name = overrides.name
		base.NamespacePath = nil
		base.AdditionalInfo = nil
		return
	}
	base.Name = cmp.Or(base.Name, overrides.name)
}

// repoProviderList is the single source of truth for the --repo-provider
// allowed values
const repoProviderList = "github, gitlab, bitbucket, bitbucket_cloud, bitbucket_dc, azure-devops, azure_devops_services, azure_devops_server, git, subversion"

var allowedRepoProviders = func() map[string]struct{} {
	m := make(map[string]struct{})
	for _, provider := range strings.Split(repoProviderList, ", ") {
		m[provider] = struct{}{}
	}
	return m
}()

func validateRepoFlags(repoURL, repoProvider string, validateURL bool) error {
	if validateURL && !validRepoURL(repoURL) {
		return fmt.Errorf("--repo-url '%s' is not a valid URL", repoURL)
	}
	if repoProvider == "" {
		return nil
	}
	if _, ok := allowedRepoProviders[repoProvider]; !ok {
		return fmt.Errorf("--repo-provider '%s' is not allowed. Must be one of: %s", repoProvider, repoProviderList)
	}
	return nil
}

func validRepoURL(value string) bool {
	if value == "" {
		return true
	}
	parsed, err := url.Parse(value)
	return err == nil && parsed.Scheme != "" && parsed.Host != ""
}
