package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/stretchr/testify/require"
)

// A library is imported by its package, not its path, so it can be kept
// wherever its own repository keeps it.
func (suite *EvaluatePolicyCommandTestSuite) TestAPolicyAndALibraryTravelAsOneBundle() {
	control := suite.T().TempDir()
	writeFile(suite.T(), filepath.Join(control, "policy.rego"), "package policy\nimport data.ergo\n")
	writeFile(suite.T(), filepath.Join(control, "README.md"), "control notes\n")
	library := suite.T().TempDir()
	writeFile(suite.T(), filepath.Join(library, "ergo.rego"), "package ergo\n")
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.policyCmd(server.URL, control, filepath.Join(library, "ergo.rego")))

	require.NoError(suite.T(), err)
	require.Len(suite.T(), fake.created, 1, "one evaluation, not one per --path")
	files := fake.created[0]["policy"].(map[string]any)["files"].(map[string]any)
	require.Equal(suite.T(), []string{"README.md", "ergo.rego", "policy.rego"}, sortedKeys(files))
	require.Equal(suite.T(), "package ergo\n", files["ergo.rego"])
}

// The evaluator reads a data file into data at its directory's path, so each
// root keeps its own layout, as with opa eval -d one -d two.
func (suite *EvaluatePolicyCommandTestSuite) TestEachRootIsKeyedRelativeToItself() {
	control := suite.T().TempDir()
	writeFile(suite.T(), filepath.Join(control, "policy.rego"), "package policy\n")
	library := suite.T().TempDir()
	writeFile(suite.T(), filepath.Join(library, "lib", "ergo.rego"), "package ergo\n")
	writeFile(suite.T(), filepath.Join(library, "controls", "x", "data.yaml"), "a: 1\n")
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.policyCmd(server.URL, control, library))

	require.NoError(suite.T(), err)
	files := fake.created[0]["policy"].(map[string]any)["files"].(map[string]any)
	require.Equal(suite.T(), []string{"controls/x/data.yaml", "lib/ergo.rego", "policy.rego"}, sortedKeys(files))
}

// Keeping either one would change what the policy decides.
func (suite *EvaluatePolicyCommandTestSuite) TestTwoLoadedFilesUnderOneNameAreRefused() {
	for _, name := range []string{"policy.rego", "data.yaml", "data.json", "policy.ergo.yml"} {
		suite.Run(name, func() {
			first := suite.T().TempDir()
			second := suite.T().TempDir()
			writeFile(suite.T(), filepath.Join(first, "main.rego"), "package policy\n")
			writeFile(suite.T(), filepath.Join(first, name), "x\n")
			writeFile(suite.T(), filepath.Join(second, name), "y\n")
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, _, _, _, err := executeCommandC(suite.policyCmd(server.URL, first, second))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), name)
			require.Contains(suite.T(), err.Error(), "--path "+first)
			require.Contains(suite.T(), err.Error(), "--path "+second)
			require.Empty(suite.T(), fake.created, "nothing is sent")
		})
	}
}

// Two files that are only read by people cannot change the verdict, and the
// policy named first is the one whose notes a reader expects.
func (suite *EvaluatePolicyCommandTestSuite) TestTheFirstPolicyKeepsANameOnlyPeopleRead() {
	for _, name := range []string{"README.md", "policy_test.rego"} {
		suite.Run(name, func() {
			first := suite.T().TempDir()
			second := suite.T().TempDir()
			writeFile(suite.T(), filepath.Join(first, "policy.rego"), "package policy\n")
			writeFile(suite.T(), filepath.Join(first, name), "first\n")
			writeFile(suite.T(), filepath.Join(second, "ergo.rego"), "package ergo\n")
			writeFile(suite.T(), filepath.Join(second, name), "second\n")
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, _, _, stderr, err := executeCommandC(suite.policyCmd(server.URL, first, second))

			require.NoError(suite.T(), err)
			files := fake.created[0]["policy"].(map[string]any)["files"].(map[string]any)
			require.Equal(suite.T(), "first\n", files[name])
			require.Contains(suite.T(), files, "ergo.rego")
			require.Contains(suite.T(), stderr, name)
			require.Contains(suite.T(), stderr, second, "the copy left behind is named")
		})
	}
}

// A script that repeats the flag means the same policy, not a clash with itself.
func (suite *EvaluatePolicyCommandTestSuite) TestARepeatedRootIsSentOnce() {
	control := suite.T().TempDir()
	writeFile(suite.T(), filepath.Join(control, "policy.rego"), "package policy\n")
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.policyCmd(server.URL, control, control+"/", control+"/../"+filepath.Base(control)))

	require.NoError(suite.T(), err)
	files := fake.created[0]["policy"].(map[string]any)["files"].(map[string]any)
	require.Equal(suite.T(), []string{"policy.rego"}, sortedKeys(files))
}

// A root inside another sends each of its files under two names, which the
// evaluator reads as two modules declaring the same rules.
func (suite *EvaluatePolicyCommandTestSuite) TestARootInsideAnotherIsRefused() {
	control := suite.T().TempDir()
	writeFile(suite.T(), filepath.Join(control, "policy.rego"), "package policy\n")
	writeFile(suite.T(), filepath.Join(control, "lib", "x.rego"), "package lib\n")
	inner := filepath.Join(control, "lib")
	for name, roots := range map[string][]string{
		"directory after":  {control, inner},
		"directory before": {inner, control},
		"file":             {control, filepath.Join(inner, "x.rego")},
	} {
		suite.Run(name, func() {
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, _, _, _, err := executeCommandC(suite.policyCmd(server.URL, roots...))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), "--path "+roots[0])
			require.Contains(suite.T(), err.Error(), roots[1])
			require.Empty(suite.T(), fake.created, "nothing is sent")
		})
	}
}

func (suite *EvaluatePolicyCommandTestSuite) TestTheCapsCountEveryRootTogether() {
	first := suite.T().TempDir()
	second := suite.T().TempDir()
	for i := 0; i <= maxPolicyBundleFiles/2; i++ {
		writeFile(suite.T(), filepath.Join(first, fmt.Sprintf("a-%d.rego", i)), "package a\n")
		writeFile(suite.T(), filepath.Join(second, fmt.Sprintf("b-%d.rego", i)), "package b\n")
	}
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.policyCmd(server.URL, first, second))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), fmt.Sprintf("%d", maxPolicyBundleFiles))
	require.Empty(suite.T(), fake.created)
}

// The API takes at least one file.
func (suite *EvaluatePolicyCommandTestSuite) TestAnEmptyDirectoryIsRefused() {
	directory := suite.T().TempDir()
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(fmt.Sprintf(
		"evaluate policy --context trail=my-flow/my-trail --path %s "+
			"--host %s --org test-org --api-token test-token --max-api-retries 0", directory, server.URL))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), directory)
	require.Empty(suite.T(), fake.created)
}

func (suite *EvaluatePolicyCommandTestSuite) TestABundleOverTheCapsIsRefusedWithTheCapNamed() {
	for _, test := range []struct {
		name  string
		build func(string)
		says  string
	}{
		{"too many files", func(directory string) {
			for i := 0; i <= maxPolicyBundleFiles; i++ {
				require.NoError(suite.T(), os.WriteFile(
					filepath.Join(directory, fmt.Sprintf("policy-%d.rego", i)),
					[]byte("package policy\n"), 0644))
			}
		}, fmt.Sprintf("%d", maxPolicyBundleFiles)},
		{"too many bytes", func(directory string) {
			source := make([]byte, serverPolicyMaxBytes+1)
			for i := range source {
				source[i] = 'a'
			}
			require.NoError(suite.T(), os.WriteFile(
				filepath.Join(directory, "policy.rego"), source, 0644))
		}, fmt.Sprintf("%d", serverPolicyMaxBytes)},
	} {
		suite.Run(test.name, func() {
			directory := suite.T().TempDir()
			test.build(directory)
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, _, _, _, err := executeCommandC(fmt.Sprintf(
				"evaluate policy --context trail=my-flow/my-trail --path %s "+
					"--host %s --org test-org --api-token test-token --max-api-retries 0",
				directory, server.URL))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), test.says)
			require.Empty(suite.T(), fake.created, "nothing is sent")
		})
	}
}
