package aws

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3Types "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// S3ObjectFilter selects keys by literal prefix or regular expression.
// Include and exclude filters are mutually exclusive at the CLI.
type S3ObjectFilter struct {
	IncludePaths []string
	IncludeRegex []string
	ExcludePaths []string
	ExcludeRegex []string
}

func (filter S3ObjectFilter) isSet() bool {
	return len(filter.IncludePaths)+len(filter.IncludeRegex)+len(filter.ExcludePaths)+len(filter.ExcludeRegex) > 0
}

func (filter S3ObjectFilter) compile() (s3CompiledFilter, error) {
	include, err := compilePathRegex(filter.IncludeRegex)
	if err != nil {
		return s3CompiledFilter{}, err
	}
	exclude, err := compilePathRegex(filter.ExcludeRegex)
	if err != nil {
		return s3CompiledFilter{}, err
	}
	return s3CompiledFilter{
		include: s3PathFilter{paths: filter.IncludePaths, regex: include},
		exclude: s3PathFilter{paths: filter.ExcludePaths, regex: exclude},
	}, nil
}

type s3CompiledFilter struct {
	include s3PathFilter
	exclude s3PathFilter
}

type s3PathFilter struct {
	paths []string
	regex []*regexp.Regexp
}

// shouldExcludePath applies includes first. With only excludes, any matching
// literal prefix or compiled regular expression removes the object.
func (filter s3CompiledFilter) shouldExcludePath(key string) bool {
	if len(filter.include.paths)+len(filter.include.regex) > 0 {
		return !filter.include.matches(key)
	}
	return filter.exclude.matches(key)
}

func (filter s3PathFilter) matches(key string) bool {
	return slices.ContainsFunc(filter.paths, func(prefix string) bool {
		return strings.HasPrefix(key, strings.TrimLeft(prefix, "/"))
	}) || slices.ContainsFunc(filter.regex, func(pattern *regexp.Regexp) bool {
		return pattern.MatchString(key)
	})
}

// compilePathRegex pre-compiles patterns once for all listed objects.
func compilePathRegex(patterns []string) ([]*regexp.Regexp, error) {
	if len(patterns) == 0 {
		return nil, nil
	}
	compiled := make([]*regexp.Regexp, 0, len(patterns))
	for _, pattern := range patterns {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid path regex pattern %q: %v", pattern, err)
		}
		compiled = append(compiled, re)
	}
	return compiled, nil
}

// s3Object is one listed object that survived the include and exclude filters.
type s3Object struct {
	key          string
	lastModified time.Time
	size         int64
}

// listMatchingS3Objects drops folder markers and filtered keys, keeping the
// remaining objects in listing order.
func listMatchingS3Objects(client S3ListAPI, bucket string, filter s3CompiledFilter) ([]s3Object, error) {
	objects := []s3Object{}
	seen := map[string]bool{}
	paginator := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{Bucket: aws.String(bucket)})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(context.TODO())
		if err != nil {
			return nil, err
		}
		objects, err = filter.appendPage(bucket, page.Contents, seen, objects)
		if err != nil {
			return nil, err
		}
	}
	return objects, nil
}

func (filter s3CompiledFilter) appendPage(bucket string, entries []s3Types.Object, seen map[string]bool, objects []s3Object) ([]s3Object, error) {
	for _, entry := range entries {
		// Dropping an entry with no key would lose an object silently.
		if entry.Key == nil {
			return nil, fmt.Errorf("bucket [%s] listed an object with no key", bucket)
		}
		key := *entry.Key
		if strings.HasSuffix(key, "/") || filter.shouldExcludePath(key) {
			continue
		}
		// Check only keys that reach the fingerprint. Collision reporting
		// relies on distinct keys, and this bounds memory by the filtered set.
		if seen[key] {
			return nil, fmt.Errorf("bucket [%s] listed object key [%s] more than once", bucket, key)
		}
		seen[key] = true
		// A missing timestamp contributes a fingerprint but no snapshot time.
		objects = append(objects, s3Object{
			key:          key,
			lastModified: aws.ToTime(entry.LastModified),
			size:         aws.ToInt64(entry.Size),
		})
	}
	return objects, nil
}
