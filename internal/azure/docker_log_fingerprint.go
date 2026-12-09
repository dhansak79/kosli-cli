package azure

import (
	"bytes"
	"regexp"
	"strings"
	"time"

	"github.com/distribution/reference"
	"github.com/kosli-dev/cli/internal/logger"
)

// platformLinePrefix opens every line the App Service platform writes to the
// docker log. Container stdout shares the stream but is timestamped by Docker
// at nanosecond precision with no level or dash, so this shape is what tells a
// platform line from a container line written to look like one.
//
// Submatches are read by name (see group), so the prefix may gain groups.
const platformLinePrefix = `^(?P<ts>\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z) [A-Z]+\s+-\s+`

var (
	platformDigestLine = regexp.MustCompile(platformLinePrefix + `Digest: sha256:(?P<digest>[0-9a-f]{64})\s*$`)
	// The "docker run" line is the start marker: the container's output can only
	// appear after it, and unlike "Starting container for site" it names the
	// site and the image.
	platformRunLine   = regexp.MustCompile(platformLinePrefix + `docker run (?P<args>.*)$`)
	platformReadyLine = regexp.MustCompile(platformLinePrefix +
		`Container \S+ for site (?P<site>\S+) initialized successfully and is ready to serve requests\.\s*$`)
)

// group is the named submatch of m, or "" for a name re lacks; a bad name must
// not panic the snapshot.
func group(re *regexp.Regexp, m [][]byte, name string) string {
	i := re.SubexpIndex(name)
	if i < 0 || i >= len(m) {
		return ""
	}
	return string(m[i])
}

// extractImageFingerprintAndStartedTimestampFromLogs reads the digest of the
// container running for appName from the app's docker log. imageName is the
// reference the app's configuration names.
//
// The digest is the platform's own record of the site's last start, its
// "docker run" line: the digest it pins the configured image to or, when it ran
// a tag, the last platform "Digest:" line before it. Anything after the start
// is the container's own output and cannot name the fingerprint
// (kosli-dev/server#6881). The latest start wins because one log window can
// hold several deployments.
//
// startedAt is when the platform reported that container ready, 0 if it has not
// yet. A start after a ready report is reported only when it names the digest
// that was ready, since that is a scale-out or restart and keeps the earlier
// ready time. A different digest is a replacement in flight, and a ready
// container whose own start precedes the window has an unknown digest; in both
// cases nothing is reported until the new container is ready.
//
// No log content can fail the snapshot: lines have no length cap, and a line of
// platform shape but invalid content is skipped.
func extractImageFingerprintAndStartedTimestampFromLogs(logs []byte, appName, imageName string, logger *logger.Logger) (string, int64) {
	deployment := appLogDeployment{appName: appName, logger: logger}
	if named, err := reference.ParseNormalizedNamed(imageName); err == nil {
		deployment.repository = canonicalRepository(named)
	}
	for line := range bytes.Lines(logs) {
		deployment.observe(bytes.TrimRight(line, "\r\n"))
	}
	return deployment.fingerprint()
}

type appLogDeployment struct {
	appName                   string
	repository                imageRepository
	logger                    *logger.Logger
	pulledDigest              string
	startedDigest             string
	readyDigest               string
	readyAt                   int64
	startSeen                 bool
	initializedSeen           bool
	initializedAfterLastStart bool
}

func (deployment *appLogDeployment) observe(line []byte) {
	if match := platformDigestLine.FindSubmatch(line); match != nil {
		deployment.pulledDigest = group(platformDigestLine, match, "digest")
		return
	}
	if match := platformRunLine.FindSubmatch(line); match != nil {
		args := dockerRunArgs(strings.Fields(group(platformRunLine, match, "args")))
		deployment.recordStart(args, line)
		return
	}
	if match := platformReadyLine.FindSubmatch(line); match != nil {
		deployment.recordReady(match)
	}
}

func (deployment *appLogDeployment) recordStart(args dockerRunArgs, line []byte) {
	if !args.isForSite(deployment.appName) {
		deployment.logger.Debug("skipping a docker run line that does not name site %s: %s", deployment.appName, line)
		return
	}
	deployment.startedDigest = deployment.pulledDigest
	if digest := args.deployedDigest(deployment.repository); digest != "" {
		deployment.startedDigest = digest
	}
	deployment.startSeen = true
	deployment.initializedAfterLastStart = false
}

func (deployment *appLogDeployment) recordReady(match [][]byte) {
	if !strings.EqualFold(group(platformReadyLine, match, "site"), deployment.appName) {
		return
	}
	readyAt, err := time.Parse(time.RFC3339Nano, group(platformReadyLine, match, "ts"))
	if err != nil {
		return
	}
	deployment.initializedSeen = true
	if !deployment.startSeen {
		return
	}
	deployment.readyAt = readyAt.Unix()
	deployment.readyDigest = deployment.startedDigest
	deployment.initializedAfterLastStart = true
}

func (deployment *appLogDeployment) fingerprint() (string, int64) {
	if !deployment.startSeen || deployment.startedDigest == "" {
		return "", 0
	}
	if deployment.initializedSeen && !deployment.initializedAfterLastStart {
		if deployment.startedDigest != deployment.readyDigest {
			return "", 0
		}
	}
	return deployment.startedDigest, deployment.readyAt
}
