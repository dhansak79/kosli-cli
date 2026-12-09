package github

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	gh "github.com/google/go-github/v93/github"
	"github.com/kosli-dev/cli/internal/types"
	"golang.org/x/oauth2"
)

type GithubConfig struct {
	Token      string
	BaseURL    string
	Org        string
	Repository string
	Debug      bool
	// Sleep replaces the wait between GraphQL retries — every retry, including
	// the follow-up page queries of both PR-evidence entry points. Nil means an
	// interruptible wait that returns as soon as the context is cancelled;
	// setting it bypasses that, so leave it nil to exercise cancellation.
	Sleep func(time.Duration)
}

type GithubFlagsTempValueHolder struct {
	Token      string
	BaseURL    string
	Org        string
	Repository string
}

// NewGithubConfig normalizes the repository name before creating the retriever.
func NewGithubConfig(config GithubConfig) *GithubConfig {
	// GitHub Actions sets GITHUB_REPOSITORY to "org/repository".
	config.Repository = extractRepoName(config.Repository)
	return &config
}

// extractRepoName returns repository name from 'org/repository_name' string.
func extractRepoName(fullRepositoryName string) string {
	return fullRepositoryName[strings.LastIndexByte(fullRepositoryName, '/')+1:]
}

// NewGithubClientFromToken returns Github client with a token and context.
// When debug is true the underlying transport is wrapped so every HTTP
// request and response (REST and GraphQL) is dumped to stderr.
//
// debugTransport is installed as oauth2.Transport.Base (not as a wrapper
// around it) so the Authorization header that oauth2 attaches is visible
// in the dump — otherwise debug logs the request before oauth2 adds the
// header and we lose the ability to verify it was actually sent.
func NewGithubClientFromToken(ctx context.Context, ghToken string, baseURL string, debug bool) (*gh.Client, error) {
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: ghToken},
	)
	tc := oauth2.NewClient(ctx, ts)
	if debug {
		t := tc.Transport.(*oauth2.Transport)
		base := t.Base
		if base == nil {
			base = http.DefaultTransport
		}
		t.Base = &debugTransport{base: base, out: os.Stderr}
	}
	opts := []gh.ClientOptionsFunc{gh.WithHTTPClient(tc)}
	if baseURL != "" {
		opts = append(opts, gh.WithEnterpriseURLs(baseURL, baseURL))
	}
	return gh.NewClient(opts...)
}

func graphqlEndpoint(baseURL string) string {
	if baseURL == "" || baseURL == "https://api.github.com" {
		return "https://api.github.com/graphql"
	}
	result, _ := url.JoinPath(baseURL, "api/graphql")
	return result
}

func (c *GithubConfig) ProviderAndLabel() (string, string) {
	return "github", "pull request"
}

// NewGithubRetrieverFunc creates a types.PRRetriever from GitHub configuration.
// It can be replaced in tests to inject a FakeGitHubClient.
var NewGithubRetrieverFunc = defaultNewGithubRetriever

func defaultNewGithubRetriever(config GithubConfig) types.PRRetriever {
	return NewGithubConfig(config)
}

// ResetGithubRetrieverFunc restores NewGithubRetrieverFunc to its default.
func ResetGithubRetrieverFunc() {
	NewGithubRetrieverFunc = defaultNewGithubRetriever
}

// debugOut is where debug output goes, or nil when --debug is off.
func (c *GithubConfig) debugOut() io.Writer {
	if c.Debug {
		return os.Stderr
	}
	return nil
}
