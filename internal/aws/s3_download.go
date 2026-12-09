package aws

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/kosli-dev/cli/internal/digest"
	"github.com/kosli-dev/cli/internal/logger"
	"golang.org/x/sync/semaphore"
)

// DownloadLimits bounds the object downloads in flight at once when
// fingerprinting a bucket.
type DownloadLimits struct {
	// Concurrency is the number of objects downloading at the same time. Each
	// one may buffer up to five 8 MiB parts in memory while it writes, so memory
	// rises with this figure independently of BytesInFlight.
	Concurrency int
	// BytesInFlight caps the sum of the listed sizes of the objects downloading
	// at the same time, and so the temp disk they occupy. An object larger than
	// the whole budget downloads alone.
	BytesInFlight int64
}

// DefaultDownloadLimits keeps peak temp disk near half a gigabyte, which fits
// Lambda's default /tmp, and part buffers near 320 MiB of memory.
var DefaultDownloadLimits = DownloadLimits{Concurrency: 8, BytesInFlight: 512 << 20}

// DefaultMetadataConcurrency is how many checksum reads run at once when
// fingerprinting from S3 metadata. A HeadObject holds no part buffers or temp
// disk, so it is sized against S3's request rate instead: 32 at a 30 ms round
// trip is about 1,000 reads a second, well under the 5,500 S3 allows per prefix.
const DefaultMetadataConcurrency = 32

// fetchDigests keeps the worker count and temp disk bounded. Workers write
// digests by listing index and stop after the first transport error.
func (run s3FingerprintRun) fetchDigests(tempDir string, objects []s3Object, files []digest.VirtualFile, indexes []int) ([]int, error) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	batch := s3DigestBatch{
		source:   run.source,
		tempDir:  tempDir,
		objects:  objects,
		files:    files,
		budget:   semaphore.NewWeighted(max(run.limits.BytesInFlight, 1)),
		maxBytes: run.limits.BytesInFlight,
	}
	firstErr := make(chan error, 1)
	fail := func(err error) {
		select {
		case firstErr <- err:
		default: // an earlier failure is already recorded
		}
		cancel()
	}

	work := make(chan int)
	var wg sync.WaitGroup
	for range min(max(run.limits.Concurrency, 1), len(indexes)) {
		wg.Go(func() {
			for index := range work {
				if err := batch.readObject(ctx, index); err != nil {
					fail(err)
					return
				}
			}
		})
	}
	sendS3DigestWork(ctx, work, indexes)
	close(work)
	wg.Wait()

	select {
	case err := <-firstErr:
		return nil, err
	default:
	}
	return batch.unusableChecksums(run.downloader.logger)
}

func sendS3DigestWork(ctx context.Context, work chan<- int, indexes []int) {
	for _, index := range indexes {
		select {
		case work <- index:
		case <-ctx.Done():
			return
		}
	}
}

type s3DigestBatch struct {
	source   s3DigestSource
	tempDir  string
	objects  []s3Object
	files    []digest.VirtualFile
	budget   *semaphore.Weighted
	maxBytes int64

	mu       sync.Mutex
	unusable []error
	skipped  []int
}

func (batch *s3DigestBatch) readObject(ctx context.Context, index int) error {
	sha256, err := batch.objectDigest(ctx, batch.objects[index])
	if err == nil {
		batch.files[index].Sha256 = sha256
		return nil
	}
	var unusableErr unusableChecksumError
	if !errors.As(err, &unusableErr) {
		return err
	}

	// Report unusable stored checksums together after the other reads finish.
	batch.mu.Lock()
	batch.unusable = append(batch.unusable, err)
	batch.skipped = append(batch.skipped, index)
	batch.mu.Unlock()
	return nil
}

func (batch *s3DigestBatch) objectDigest(ctx context.Context, object s3Object) (string, error) {
	if !batch.source.usesDisk {
		return batch.source.sha256(ctx, batch.tempDir, object)
	}
	// An object larger than the budget takes all of it and runs alone.
	weight := max(min(object.size, batch.maxBytes), 1)
	if err := batch.budget.Acquire(ctx, weight); err != nil {
		return "", err
	}
	defer batch.budget.Release(weight)
	return batch.source.sha256(ctx, batch.tempDir, object)
}

func (batch *s3DigestBatch) unusableChecksums(logger *logger.Logger) ([]int, error) {
	if len(batch.unusable) == 0 {
		return nil, nil
	}
	if !batch.source.skipUnusable {
		return nil, combineUnusableChecksumErrors(batch.unusable)
	}
	for _, err := range batch.unusable {
		logger.Debug("%s", err)
	}
	return batch.skipped, nil
}

type s3ObjectDownloader struct {
	client S3DownloadAPI
	bucket string
	logger *logger.Logger
}

// digestSource is the content-mode source: download, hash, remove.
func (downloader s3ObjectDownloader) digestSource() s3DigestSource {
	return s3DigestSource{
		sha256: func(ctx context.Context, tempDir string, object s3Object) (string, error) {
			return downloader.hashObject(ctx, tempDir, object.key, nil)
		},
		usesDisk: true,
	}
}

// hashObject uses a fresh temp file and lets inspect read it, when given,
// before hashing. The OS supplies the file name independently of the object key.
func (downloader s3ObjectDownloader) hashObject(ctx context.Context, tempDir, key string, inspect func(*os.File) error) (string, error) {
	file, err := os.CreateTemp(tempDir, "object-*")
	if err != nil {
		return "", fmt.Errorf("object key [%s]: %w", key, err)
	}
	defer downloader.closeAndRemove(file, key)

	result, err := downloader.client.DownloadObject(ctx, &transfermanager.DownloadObjectInput{
		Bucket:   aws.String(downloader.bucket),
		Key:      aws.String(key),
		WriterAt: file,
	})
	if err != nil {
		return "", fmt.Errorf("failed to download object key [%s]: %w", key, err)
	}
	if result.ContentLength != nil {
		downloader.logger.Debug("downloaded object key [%s]: %d bytes", key, *result.ContentLength)
	}
	if inspect != nil {
		if err := inspect(file); err != nil {
			return "", fmt.Errorf("object key [%s]: %w", key, err)
		}
	}
	sha256, err := digest.FileSha256(file.Name(), downloader.logger)
	if err != nil {
		return "", fmt.Errorf("failed to hash object key [%s]: %w", key, err)
	}
	return sha256, nil
}

func (downloader s3ObjectDownloader) closeAndRemove(file *os.File, key string) {
	// Close before remove: Windows will not delete an open file.
	if err := file.Close(); err != nil {
		downloader.logger.Warn("failed to close temp file for object key [%s]: %v", key, err)
	}
	if err := os.Remove(file.Name()); err != nil {
		downloader.logger.Warn("failed to remove temp file for object key [%s]: %v", key, err)
	}
}
