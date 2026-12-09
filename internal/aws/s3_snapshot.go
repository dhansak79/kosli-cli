package aws

import (
	"fmt"
	"time"

	"github.com/kosli-dev/cli/internal/digest"
	"github.com/kosli-dev/cli/internal/logger"
)

// S3EnvRequest represents the PUT request body to be sent to kosli from a server
type S3EnvRequest struct {
	Artifacts []*S3Data `json:"artifacts"`
}

// S3Data represents the harvested S3 artifacts data
type S3Data struct {
	Digests               map[string]string `json:"digests"`
	LastModifiedTimestamp int64             `json:"creationTimestamp"`
}

// S3SnapshotOptions identifies the bucket, object filters, and download limits.
type S3SnapshotOptions struct {
	Bucket string
	Filter S3ObjectFilter
	Limits DownloadLimits
}

// GetS3Data returns a digest and metadata of the S3 bucket content.
func (staticCreds *AWSStaticCreds) GetS3Data(options S3SnapshotOptions, logger *logger.Logger) ([]*S3Data, error) {
	client, err := NewS3ClientFunc(staticCreds)
	if err != nil {
		return []*S3Data{}, err
	}
	return getS3DataFromClient(client, options, logger)
}

// getS3DataFromClient harvests bucket content by downloading and hashing objects.
func getS3DataFromClient(client S3API, options S3SnapshotOptions, logger *logger.Logger) ([]*S3Data, error) {
	downloader := s3ObjectDownloader{client: client, bucket: options.Bucket, logger: logger}
	return getS3DataWithSource(client, downloader.digestSource(), options, logger)
}

// getS3DataWithSource lists and filters the bucket, then fingerprints its objects.
func getS3DataWithSource(client S3API, source s3DigestSource, options S3SnapshotOptions, logger *logger.Logger) ([]*S3Data, error) {
	filter, err := options.Filter.compile()
	if err != nil {
		return []*S3Data{}, err
	}
	objects, err := listMatchingS3Objects(client, options.Bucket, filter)
	if err != nil {
		return []*S3Data{}, err
	}
	if len(objects) == 0 {
		return reportEmptyS3Listing(options, logger)
	}
	newest := newestS3Modification(objects)
	if newest.IsZero() {
		return []*S3Data{}, fmt.Errorf("bucket [%s] reported no modification time for any matching object", options.Bucket)
	}

	run := s3FingerprintRun{
		downloader: s3ObjectDownloader{client: client, bucket: options.Bucket, logger: logger},
		source:     source,
		limits:     options.Limits,
	}
	fingerprint, err := run.fingerprintObjects(objects)
	if err != nil {
		return []*S3Data{}, err
	}
	return s3SnapshotData(options.Bucket, fingerprint, newest, logger)
}

func reportEmptyS3Listing(options S3SnapshotOptions, logger *logger.Logger) ([]*S3Data, error) {
	// A filter that leaves nothing may be mistyped, so that case is a warning.
	if options.Filter.isSet() {
		logger.Warn("no object in bucket [%s] matches the include and exclude filters (or the bucket is empty); reporting it as an empty bucket", options.Bucket)
	} else {
		logger.Info("bucket [%s] holds no objects; reporting it as an empty bucket", options.Bucket)
	}
	return emptyS3Bucket(options.Bucket, logger)
}

func s3SnapshotData(bucket string, fingerprint s3Fingerprint, newest time.Time, logger *logger.Logger) ([]*S3Data, error) {
	if len(fingerprint.skipped) > 0 {
		logger.Warn("%s", skippedS3ObjectsWarning(bucket, fingerprint))
		if len(fingerprint.fingerprinted) == 0 {
			logger.Warn("no object in bucket [%s] is left to fingerprint; reporting it as an empty bucket", bucket)
			return emptyS3Bucket(bucket, logger)
		}
		newest = newestS3Modification(fingerprint.fingerprinted)
		if newest.IsZero() {
			return []*S3Data{}, fmt.Errorf("bucket [%s] reported no modification time for any fingerprinted object", bucket)
		}
	}
	return []*S3Data{{Digests: map[string]string{bucket: fingerprint.sha256}, LastModifiedTimestamp: newest.Unix()}}, nil
}

// emptyS3Bucket is what a bucket with nothing to fingerprint is reported as:
// still the one artifact of the snapshot, fingerprinted as an empty directory.
// No object supplies a modification time, so the timestamp is zero, which also
// keeps successive snapshots of an empty bucket identical.
func emptyS3Bucket(bucket string, logger *logger.Logger) ([]*S3Data, error) {
	sha256, err := digest.VirtualDirSha256(nil, nil, logger)
	if err != nil {
		return []*S3Data{}, err
	}
	return []*S3Data{{Digests: map[string]string{bucket: sha256}, LastModifiedTimestamp: 0}}, nil
}

// newestS3Modification returns the latest modification time among objects, or
// the zero time when none reported one.
func newestS3Modification(objects []s3Object) time.Time {
	var newest time.Time
	for _, object := range objects {
		if object.lastModified.After(newest) {
			newest = object.lastModified
		}
	}
	return newest
}
