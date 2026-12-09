package aws

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"sort"

	"github.com/kosli-dev/cli/internal/digest"
	"github.com/kosli-dev/cli/internal/logger"
)

// s3DigestSource supplies each object's content sha256 to the fingerprint
// pipeline. It is the only part that varies by source, so two sources cannot
// fingerprint the same bucket differently.
type s3DigestSource struct {
	// sha256 returns the hex digest of an object's content. tempDir is scratch
	// space the pipeline removes afterwards.
	sha256 func(ctx context.Context, tempDir string, object s3Object) (string, error)
	// usesDisk means an object's listed size occupies temp disk while sha256
	// runs, so it counts against DownloadLimits.BytesInFlight.
	usesDisk bool
	// skipUnusable leaves an object whose sha256 fails with an
	// unusableChecksumError out of the fingerprint instead of failing it.
	skipUnusable bool
}

// s3Fingerprint is the outcome of fingerprinting a bucket's objects.
type s3Fingerprint struct {
	// sha256 is empty when no object was fingerprinted.
	sha256 string
	// fingerprinted holds the objects the fingerprint was computed over, in
	// listing order.
	fingerprinted []s3Object
	// skipped holds the keys left out for an unusable checksum, sorted.
	skipped []string
	// read counts the objects whose digest was asked of the source.
	read int
}

type s3FingerprintRun struct {
	downloader s3ObjectDownloader
	source     s3DigestSource
	limits     DownloadLimits
}

// fingerprintS3Objects fingerprints the objects with the download source.
func fingerprintS3Objects(client S3DownloadAPI, objects []s3Object, options S3SnapshotOptions, logger *logger.Logger) (string, error) {
	downloader := s3ObjectDownloader{client: client, bucket: options.Bucket, logger: logger}
	run := s3FingerprintRun{downloader: downloader, source: downloader.digestSource(), limits: options.Limits}
	fingerprint, err := run.fingerprintObjects(objects)
	return fingerprint.sha256, err
}

// fingerprintObjects combines the (virtual path, sha256) pairs as
// digest.DirSha256 would on disk. A single object is fingerprinted as a file.
// The root .kosli_ignore is downloaded with either source because its rules
// decide which other objects contribute to the fingerprint.
func (run s3FingerprintRun) fingerprintObjects(objects []s3Object) (s3Fingerprint, error) {
	files, err := s3FingerprintManifest(objects)
	if err != nil {
		return s3Fingerprint{}, err
	}
	tempDir, err := os.MkdirTemp("", "bucketContent")
	if err != nil {
		return s3Fingerprint{}, err
	}
	defer removeS3ScratchDirectory(tempDir, run.downloader.logger)

	if file, ok := digest.SingleVirtualFile(files); ok {
		return run.fingerprintFile(tempDir, objects[0], file)
	}
	return run.fingerprintDirectory(tempDir, objects, files)
}

func s3FingerprintManifest(objects []s3Object) ([]digest.VirtualFile, error) {
	keys := make([]string, len(objects))
	for i, object := range objects {
		keys[i] = object.key
	}
	paths, err := virtualPathsForS3Keys(keys)
	if err != nil {
		return nil, err
	}
	// The manifest starts as paths only. Digests are filled in by listing index.
	files := make([]digest.VirtualFile, len(objects))
	for i, key := range keys {
		files[i].Path = paths[key]
	}
	return files, nil
}

func removeS3ScratchDirectory(tempDir string, logger *logger.Logger) {
	if err := os.RemoveAll(tempDir); err != nil {
		logger.Warn("failed to remove temp dir %s: %v", tempDir, err)
	}
}

func (run s3FingerprintRun) fingerprintFile(tempDir string, object s3Object, file digest.VirtualFile) (s3Fingerprint, error) {
	source := run.source
	// The ignore file is downloaded even when alone, so it needs no stored checksum.
	if file.Path == digest.IgnoreFileName {
		source = run.downloader.digestSource()
	}
	sha256, err := source.sha256(context.TODO(), tempDir, object)
	var unusableErr unusableChecksumError
	if run.source.skipUnusable && errors.As(err, &unusableErr) {
		run.downloader.logger.Debug("%s", err)
		return s3Fingerprint{skipped: []string{object.key}, read: 1}, nil
	}
	if err != nil {
		return s3Fingerprint{}, err
	}
	return s3Fingerprint{sha256: sha256, fingerprinted: []s3Object{object}, read: 1}, nil
}

func (run s3FingerprintRun) fingerprintDirectory(tempDir string, objects []s3Object, files []digest.VirtualFile) (s3Fingerprint, error) {
	ignore, err := run.downloader.readIgnoreFile(tempDir, objects, files)
	if err != nil {
		return s3Fingerprint{}, err
	}
	indexes, err := ignore.objectsNeedingDigests(objects, files, run.downloader.logger)
	if err != nil {
		return s3Fingerprint{}, err
	}

	// Each fetch writes its own slot, keeping the manifest in listing order.
	skipped, err := run.fetchDigests(tempDir, objects, files, indexes)
	if err != nil {
		return s3Fingerprint{}, err
	}
	fingerprint := s3Fingerprint{read: len(indexes)}
	if len(skipped) > 0 {
		objects, files, fingerprint.skipped = withoutSkippedS3Objects(objects, files, skipped)
	}
	fingerprint.fingerprinted = objects

	sha256, err := s3ManifestDigest(files, ignore.rules, run.downloader.logger)
	if err != nil {
		return s3Fingerprint{}, err
	}
	fingerprint.sha256 = sha256
	return fingerprint, nil
}

func s3ManifestDigest(files []digest.VirtualFile, rules []string, logger *logger.Logger) (string, error) {
	// Skipping can leave one object or none.
	if len(files) == 0 {
		return "", nil
	}
	if file, ok := digest.SingleVirtualFile(files); ok {
		return file.Sha256, nil
	}
	sha256, err := digest.VirtualDirSha256(files, rules, logger)
	return sha256, ignoreRuleError(err)
}

type s3IgnoreFile struct {
	index  int
	rules  []string
	sha256 string
}

func (downloader s3ObjectDownloader) readIgnoreFile(tempDir string, objects []s3Object, files []digest.VirtualFile) (s3IgnoreFile, error) {
	index := slices.IndexFunc(files, func(file digest.VirtualFile) bool {
		return file.Path == digest.IgnoreFileName
	})
	ignore := s3IgnoreFile{index: index}
	if index < 0 {
		return ignore, nil
	}
	// The manifest's paths are unique, so only one object can supply the root rules.
	key := objects[index].key
	sha256, err := downloader.hashObject(context.TODO(), tempDir, key, func(file *os.File) error {
		rules, err := parseS3IgnoreFile(file)
		ignore.rules = rules
		return err
	})
	if err != nil {
		return s3IgnoreFile{}, err
	}
	ignore.sha256 = sha256
	downloader.logger.Debug("object key [%s] is the bucket's %s -- excluding paths: %s", key, digest.IgnoreFileName, ignore.rules)
	return ignore, nil
}

func parseS3IgnoreFile(file *os.File) ([]string, error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	return digest.ParseIgnoreRules(file)
}

func (ignore s3IgnoreFile) objectsNeedingDigests(objects []s3Object, files []digest.VirtualFile, logger *logger.Logger) ([]int, error) {
	needed, err := digest.FilesNeedingContent(files, ignore.rules)
	if err != nil {
		return nil, ignoreRuleError(err)
	}
	var indexes []int
	for i, object := range objects {
		switch {
		case i == ignore.index:
			files[i].Sha256 = ignore.sha256
		case needed[files[i].Path]:
			indexes = append(indexes, i)
		default:
			logger.Debug("object key [%s] is excluded by %s and is not downloaded", object.key, digest.IgnoreFileName)
		}
	}
	return indexes, nil
}

// withoutSkippedS3Objects drops the objects at the skipped indexes, and their
// files, and returns the dropped keys sorted.
func withoutSkippedS3Objects(objects []s3Object, files []digest.VirtualFile, skipped []int) ([]s3Object, []digest.VirtualFile, []string) {
	drop := make(map[int]bool, len(skipped))
	keys := make([]string, 0, len(skipped))
	for _, i := range skipped {
		drop[i] = true
		keys = append(keys, objects[i].key)
	}
	sort.Strings(keys)

	keptObjects := make([]s3Object, 0, len(objects)-len(skipped))
	keptFiles := make([]digest.VirtualFile, 0, len(files)-len(skipped))
	for i := range objects {
		if !drop[i] {
			keptObjects = append(keptObjects, objects[i])
			keptFiles = append(keptFiles, files[i])
		}
	}
	return keptObjects, keptFiles, keys
}

// ignoreRuleError names the bucket's ignore file when one of its rules cannot
// be applied, and leaves any other failure as it is.
func ignoreRuleError(err error) error {
	if errors.Is(err, path.ErrBadPattern) {
		return fmt.Errorf("the bucket's %s holds a rule that cannot be applied: %w", digest.IgnoreFileName, err)
	}
	return err
}
