package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func (suite *EvaluatePolicyCommandTestSuite) TestADirectoryTravelsAsOneBundle() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(fmt.Sprintf(
		"evaluate policy --context trail=my-flow/my-trail --path testdata/policies/bundle "+
			"--host %s --org test-org --api-token test-token --max-api-retries 0", server.URL))

	require.NoError(suite.T(), err)
	files := fake.created[0]["policy"].(map[string]any)["files"].(map[string]any)
	require.Equal(suite.T(), []string{"README.md", "lib/helpers.rego", "policy.rego"}, sortedKeys(files),
		"keyed by path relative to the directory, and nothing left out by name")
	require.Contains(suite.T(), files["policy.rego"], "package policy")
	require.Contains(suite.T(), files["lib/helpers.rego"], "package lib.helpers")
}

// A policy kept at a repository's root would otherwise send its git objects
// and CI configuration, and run into the file cap.
func (suite *EvaluatePolicyCommandTestSuite) TestADirectoryLeavesItsDotDirectoriesBehind() {
	directory := suite.T().TempDir()
	for _, name := range []string{"policy.rego", ".git/HEAD", ".github/workflows/ci.yml", "lib/.hidden/x.rego"} {
		writeFile(suite.T(), filepath.Join(directory, name), "package policy\n")
	}
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(fmt.Sprintf(
		"evaluate policy --context trail=my-flow/my-trail --path %s "+
			"--host %s --org test-org --api-token test-token --max-api-retries 0", directory, server.URL))

	require.NoError(suite.T(), err)
	files := fake.created[0]["policy"].(map[string]any)["files"].(map[string]any)
	require.Equal(suite.T(), []string{"policy.rego"}, sortedKeys(files))
}

// symlink skips the test where this machine cannot make one, as Windows cannot
// without Developer Mode or elevation.
func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("cannot create a symlink here: %v", err)
	}
}

// A directory is sent as its own files: a link out of it would send whatever
// it points at, which whoever chose the directory never chose.
func (suite *EvaluatePolicyCommandTestSuite) TestALinkLeavingTheDirectoryIsRefused() {
	for _, test := range []struct {
		name   string
		target func(outside string) string
		link   string
	}{
		{"a relative link to a file",
			func(string) string { return filepath.Join("..", "outside", "secret.env") }, "notes.txt"},
		{"an absolute link to a file",
			func(outside string) string { return filepath.Join(outside, "secret.env") }, "notes.rego"},
		{"a link to a directory",
			func(outside string) string { return filepath.Join(outside, "lib") }, "lib"},
		{"a link in a subdirectory",
			func(outside string) string { return filepath.Join(outside, "secret.env") }, filepath.Join("docs", "notes.txt")},
	} {
		suite.Run(test.name, func() {
			parent := suite.T().TempDir()
			outside, directory := filepath.Join(parent, "outside"), filepath.Join(parent, "policy")
			writeFile(suite.T(), filepath.Join(outside, "secret.env"), "TOKEN=not-for-kosli\n")
			writeFile(suite.T(), filepath.Join(outside, "lib", "helpers.rego"), "package lib\n")
			writeFile(suite.T(), filepath.Join(directory, "policy.rego"), "package policy\n")
			require.NoError(suite.T(), os.MkdirAll(filepath.Dir(filepath.Join(directory, test.link)), 0755))
			symlink(suite.T(), test.target(outside), filepath.Join(directory, test.link))
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, _, _, _, err := executeCommandC(suite.policyCmd(server.URL, directory))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), filepath.ToSlash(test.link))
			require.Contains(suite.T(), err.Error(), "cannot be followed to a file inside --path "+directory)
			require.Empty(suite.T(), fake.created, "refused here, so nothing is sent")
		})
	}
}

// A link to nothing leaves nowhere, so it is not reported as one that does.
func (suite *EvaluatePolicyCommandTestSuite) TestADanglingLinkIsNamedAsOne() {
	directory := suite.T().TempDir()
	writeFile(suite.T(), filepath.Join(directory, "policy.rego"), "package policy\n")
	symlink(suite.T(), filepath.Join("docs", "missing.md"), filepath.Join(directory, "README.md"))
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.policyCmd(server.URL, directory))

	require.Error(suite.T(), err)
	require.Equal(suite.T(), "policy file README.md is a link to a file that does not exist", err.Error())
	require.Empty(suite.T(), fake.created)
}

func (suite *EvaluatePolicyCommandTestSuite) TestALinkStayingInsideTheDirectoryTravels() {
	directory := suite.T().TempDir()
	writeFile(suite.T(), filepath.Join(directory, "policy.rego"), "package policy\n")
	writeFile(suite.T(), filepath.Join(directory, "docs", "notes.md"), "notes\n")
	symlink(suite.T(), filepath.Join("docs", "notes.md"), filepath.Join(directory, "README.md"))
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.policyCmd(server.URL, directory))

	require.NoError(suite.T(), err)
	files := fake.created[0]["policy"].(map[string]any)["files"].(map[string]any)
	require.Equal(suite.T(), []string{"README.md", "docs/notes.md", "policy.rego"}, sortedKeys(files))
	require.Equal(suite.T(), "notes\n", files["README.md"])
}

// The linked directory's files already travel under their own paths, and a
// second copy under the link's name would be read as a second set of modules.
func (suite *EvaluatePolicyCommandTestSuite) TestALinkToADirectoryInsideTheDirectoryIsRefusedAsOne() {
	directory := suite.T().TempDir()
	writeFile(suite.T(), filepath.Join(directory, "policy.rego"), "package policy\n")
	writeFile(suite.T(), filepath.Join(directory, "lib", "helpers.rego"), "package lib\n")
	symlink(suite.T(), "lib", filepath.Join(directory, "shared"))
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.policyCmd(server.URL, directory))

	require.Error(suite.T(), err)
	require.Equal(suite.T(), "policy file shared is a link to a directory, which is not followed: "+
		"the directory's files are sent under their own paths", err.Error())
	require.Empty(suite.T(), fake.created)
}

// The directory is whatever --path names, so naming it through a link is the
// author's own choice of root.
func (suite *EvaluatePolicyCommandTestSuite) TestAPathThatIsALinkToADirectoryIsReadAsThatDirectory() {
	directory := suite.T().TempDir()
	writeFile(suite.T(), filepath.Join(directory, "policy.rego"), "package policy\n")
	link := filepath.Join(suite.T().TempDir(), "current")
	symlink(suite.T(), directory, link)
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.policyCmd(server.URL, link))

	require.NoError(suite.T(), err)
	files := fake.created[0]["policy"].(map[string]any)["files"].(map[string]any)
	require.Equal(suite.T(), []string{"policy.rego"}, sortedKeys(files))
}

// One file over the limit sinks the bundle whatever else is in it, so it is
// named before the rest is read.
func (suite *EvaluatePolicyCommandTestSuite) TestAFileOverTheBundleLimitIsNamed() {
	directory := suite.T().TempDir()
	writeFile(suite.T(), filepath.Join(directory, "policy.rego"), "package policy\n")
	writeFile(suite.T(), filepath.Join(directory, "data", "big.json"), strings.Repeat("x", 1048577))
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.policyCmd(server.URL, directory))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "data/big.json")
	require.Contains(suite.T(), err.Error(), "over the 1048576 byte limit")
	require.Empty(suite.T(), fake.created)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))
}

func sortedKeys(files map[string]any) []string {
	keys := make([]string, 0, len(files))
	for key := range files {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// The rule is a copy of the evaluator's loader, so each case is pinned here
// to show drift from it.
func TestEvaluatorLoads(t *testing.T) {
	for name, loads := range map[string]bool{
		"policy.rego":         true,
		"lib/helpers.rego":    true,
		"policy_test.rego":    false,
		"data.json":           true,
		"data.yaml":           true,
		"a/data.yml":          true,
		"x.ergo.yaml":         true,
		"controls/x.ergo.yml": true,
		"README.md":           false,
		"notdata.json":        false,
		"requirements.yaml":   false,
		"data.json.bak":       false,
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, loads, evaluatorLoads(name))
		})
	}
}
