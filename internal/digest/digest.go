package digest

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"regexp"

	"github.com/kosli-dev/cli/internal/logger"
	godigest "github.com/opencontainers/go-digest"
)

// FileSha256 returns a sha256 digest of a file.
func FileSha256(filepath string, logger *logger.Logger) (string, error) {
	hasher := sha256.New()
	f, err := os.Open(filepath)
	if err != nil {
		if filepath == " " {
			return "", fmt.Errorf("%s. The filename is '%s'. https://docs.kosli.com/faq/#pathimage-name-is-a-single-whitespace-character", err, filepath)
		}
		return "", err
	}
	defer func() {
		if err := f.Close(); err != nil {
			// Log warning for cleanup error
			logger.Warn("failed to close file %s: %v", filepath, err)
		}
	}()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

const validSha256Pattern = "^([a-f0-9]{64})$"

// validSha256Regexp is compiled once, so ValidateDigest does not re-compile a
// constant pattern on every call.
var validSha256Regexp = regexp.MustCompile(validSha256Pattern)

// ValidateDigest checks if a digest matches the sha256 regex
func ValidateDigest(sha256ToCheck string) error {
	if !validSha256Regexp.MatchString(sha256ToCheck) {
		return fmt.Errorf("%s is not a valid SHA256 fingerprint. It should match the pattern %v", sha256ToCheck, validSha256Pattern)
	}
	return nil
}

// Sha256FingerprintFromDigest turns a registry-supplied digest string into the
// hex fingerprint Kosli uses, rejecting any algorithm other than sha256, because
// a registry chooses the algorithm it answers with.
//
// This is the rule for the OCI and Azure Container Registry lookups. The older
// DockerImageSha256 and RemoteDockerImageSha256 paths still parse digests by
// hand and are not covered by it.
func Sha256FingerprintFromDigest(digestString string) (string, error) {
	parsed, err := godigest.Parse(digestString)
	if err != nil {
		return "", fmt.Errorf("unparseable digest %q: %w", digestString, err)
	}
	return Sha256Fingerprint(parsed)
}

// Sha256Fingerprint is the same rule for a digest that is already parsed, so a
// typed value does not have to be turned back into a string to be checked.
func Sha256Fingerprint(parsed godigest.Digest) (string, error) {
	// godigest.Digest is a string type, so a caller can hand over an unvalidated
	// one and Algorithm()/Encoded() would just split it on the colon.
	if err := parsed.Validate(); err != nil {
		return "", fmt.Errorf("invalid digest %q: %w", parsed.String(), err)
	}
	if parsed.Algorithm() != godigest.SHA256 {
		return "", fmt.Errorf("digest algorithm is %s, but Kosli fingerprints are sha256", parsed.Algorithm())
	}
	// Validate above has checked the charset and length, so the encoded portion
	// is exactly 64 lowercase hex characters here.
	return parsed.Encoded(), nil
}
