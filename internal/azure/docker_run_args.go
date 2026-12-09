package azure

import (
	"strings"

	"github.com/distribution/reference"
	"github.com/kosli-dev/cli/internal/digest"
)

// dockerRunArgs holds the unquoted arguments recorded in a platform run line.
type dockerRunArgs []string

type imageRepository struct {
	domain string
	path   string
}

// isForSite reports whether a "docker run" argument list is the site's,
// by WEBSITE_SITE_NAME or by the container name. App names are hostnames, so
// case is ignored.
func (args dockerRunArgs) isForSite(appName string) bool {
	for i, arg := range args {
		if strings.EqualFold(arg, "WEBSITE_SITE_NAME="+appName) {
			return true
		}
		if containerNameIsForSite(args.containerNameAt(i), appName) {
			return true
		}
	}
	return false
}

func (args dockerRunArgs) containerNameAt(index int) string {
	arg := args[index]
	if name, ok := strings.CutPrefix(arg, "--name="); ok {
		return name
	}
	if arg == "--name" && index+1 < len(args) {
		return args[index+1]
	}
	return ""
}

// containerNameIsForSite matches "<site>_<instance>_<hash>". The instance digit
// is required so a slot's "<site>__<slot>_..." does not pass.
func containerNameIsForSite(name, appName string) bool {
	rest, ok := strings.CutPrefix(strings.ToLower(name), strings.ToLower(appName)+"_")
	return ok && rest != "" && rest[0] >= '0' && rest[0] <= '9'
}

// deployedDigest is the digest a "docker run" argument list pins the configured
// repository to, or "" when it ran a tag or is ambiguous. The line is logged
// unquoted and split on whitespace, so an app setting value or startup command
// can also yield a token naming the repository. Every such token is a claim
// about which image ran, a tag as much as a digest, and they must all agree.
func (args dockerRunArgs) deployedDigest(repository imageRepository) string {
	var found string
	for _, arg := range args {
		claim, matches := imageDigestClaim(arg, repository)
		if !matches {
			continue
		}
		if claim == "" {
			return ""
		}
		if found != "" && found != claim {
			return ""
		}
		found = claim
	}
	return found
}

// imageDigestClaim identifies tokens naming this repository. A matching token
// with no usable digest still matters when deciding whether the line agrees.
func imageDigestClaim(argument string, repository imageRepository) (string, bool) {
	named, err := reference.ParseNormalizedNamed(argument)
	if err != nil || canonicalRepository(named) != repository {
		return "", false
	}
	digested, ok := named.(reference.Digested)
	if !ok {
		return "", true
	}
	hex, err := digest.Sha256Fingerprint(digested.Digest())
	if err != nil {
		return "", true
	}
	return hex, true
}

// canonicalRepository is a reference's repository with the Docker Hub short form
// expanded, tag and digest dropped, and the host lowercased, so the app's
// configuration and the platform's "docker run" line compare equal.
func canonicalRepository(named reference.Named) imageRepository {
	named = reference.TrimNamed(named)
	return imageRepository{domain: strings.ToLower(reference.Domain(named)), path: reference.Path(named)}
}
