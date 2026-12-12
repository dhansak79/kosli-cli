package main

import (
	_ "embed"
	"flag"
	"os"
	"regexp"
	"strings"
)

//go:embed mutation-ci-skip.txt
var mutationTestExclusions string

func configureMutationTests() error {
	if os.Getenv("KOSLI_MUTATION_CI") != "true" {
		return nil
	}

	// Gremlins also runs the compiled test binary directly to map coverage.
	// Set the flags here so the coverage map and mutant runs use the same suite.
	flag.Parse()
	var patterns []string
	for _, path := range strings.Split(mutationTestExclusions, "\n") {
		path = strings.TrimSpace(path)
		if path == "" || strings.HasPrefix(path, "#") {
			continue
		}
		parts := strings.Split(path, "/")
		for i, part := range parts {
			parts[i] = "^" + regexp.QuoteMeta(part) + "$"
		}
		patterns = append(patterns, strings.Join(parts, "/"))
	}
	if err := flag.Set("test.skip", strings.Join(patterns, "|")); err != nil {
		return err
	}
	return flag.Set("test.short", "true")
}
