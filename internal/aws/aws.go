package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/retry"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// AWSStaticCreds represents static creds provided by user
type AWSStaticCreds struct {
	AccessKeyID     string
	SecretAccessKey string
	Region          string
}

// GetConfigOptFns returns a slice of config loading options functions based on
// user-provided static creds
func (s *AWSStaticCreds) GetConfigOptFns() []func(*config.LoadOptions) error {
	optFns := []func(*config.LoadOptions) error{}
	if s.Region != "" {
		optFns = append(optFns, config.WithRegion(s.Region))
	}
	if s.AccessKeyID != "" && s.SecretAccessKey != "" {
		optFns = append(optFns, config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(s.AccessKeyID, s.SecretAccessKey, "")))
	}
	return optFns
}

// NewAWSConfigFromEnvOrFlags returns an AWS config that can be used to construct
// AWS service clients.
//
// Credentials are sourced in this order:
// 1) static credentials (from CLI flags or KOSLI env vars), if provided
// 2) AWS environment variables
// 3) shared AWS configuration/credentials files (see https://docs.aws.amazon.com/sdkref/latest/guide/file-format.html)
//
// Retry: uses adaptive mode (up to MaxAttempts attempts) with a shared in-memory token
// bucket. Commands like "kosli snapshot lambda" fetch functions concurrently
// (see GetLambdaPackageData), which can trigger AWS rate limits (HTTP 429).
// The shared token bucket slows down the entire batch of goroutines when
// throttling is detected, rather than each goroutine retrying independently.
//
// More details: https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/aws/retry
func (staticCreds *AWSStaticCreds) NewAWSConfigFromEnvOrFlags() (aws.Config, error) {
	optFns := staticCreds.GetConfigOptFns()
	optFns = append(optFns, config.WithRetryer(func() aws.Retryer {
		return retry.NewAdaptiveMode(func(o *retry.AdaptiveModeOptions) {
			o.StandardOptions = append(o.StandardOptions, func(so *retry.StandardOptions) {
				so.MaxAttempts = 10
			})
		})
	}))
	return config.LoadDefaultConfig(context.TODO(), optFns...)
}

// NewS3Client returns a new S3 API client
func (staticCreds *AWSStaticCreds) NewS3Client() (*s3.Client, error) {
	cfg, err := staticCreds.NewAWSConfigFromEnvOrFlags()
	if err != nil {
		return nil, err
	}
	return s3.NewFromConfig(cfg), nil
}

// S3ListAPI is the S3 listing operation used by this package. The real
// *s3.Client satisfies this implicitly, and the interface also satisfies
// s3.ListObjectsV2APIClient so it can drive the SDK paginator.
type S3ListAPI interface {
	ListObjectsV2(ctx context.Context, params *s3.ListObjectsV2Input, optFns ...func(*s3.Options)) (*s3.ListObjectsV2Output, error)
}

// S3DownloadAPI downloads a single object from a bucket. The real
// *transfermanager.Client satisfies this implicitly.
//
// This is the transfer manager's own operation rather than a raw S3 API call.
// Faking at this level means a fake writes object bytes straight to the
// WriterAt instead of having to reimplement the transfer manager's ranged
// GetObject/HeadObject machinery.
type S3DownloadAPI interface {
	DownloadObject(ctx context.Context, params *transfermanager.DownloadObjectInput, optFns ...func(*transfermanager.Options)) (*transfermanager.DownloadObjectOutput, error)
}

// S3HeadAPI reads an object's metadata, including the checksum S3 stores for
// it, which is returned only when the request sets ChecksumMode to
// ChecksumModeEnabled. The real *s3.Client satisfies this implicitly.
type S3HeadAPI interface {
	HeadObject(ctx context.Context, params *s3.HeadObjectInput, optFns ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
}

// S3API is the combined S3 surface that GetS3Data depends on.
type S3API interface {
	S3ListAPI
	S3DownloadAPI
	S3HeadAPI
}

// s3Client combines the real AWS clients that back S3API: *s3.Client for
// listing and metadata, and *transfermanager.Client for downloading.
type s3Client struct {
	S3ListAPI
	S3DownloadAPI
	S3HeadAPI
}

// defaultNewS3Client creates a real S3 client from credentials.
func defaultNewS3Client(creds *AWSStaticCreds) (S3API, error) {
	client, err := creds.NewS3Client()
	if err != nil {
		return nil, err
	}
	// Five parts per object is the SDK's default, pinned so the connection count,
	// objects in flight times parts, cannot move with an SDK upgrade.
	return &s3Client{
		S3ListAPI: client,
		S3DownloadAPI: transfermanager.New(client, func(o *transfermanager.Options) {
			o.Concurrency = 5
		}),
		S3HeadAPI: client,
	}, nil
}

// NewS3ClientFunc is the factory used by GetS3Data to create an S3API client.
// Tests can replace this to inject a FakeS3Client.
var NewS3ClientFunc = defaultNewS3Client

// ResetS3ClientFactory restores the default (real AWS) client factory.
func ResetS3ClientFactory() {
	NewS3ClientFunc = defaultNewS3Client
}

// NewLambdaClient returns a new Lambda API client
func (staticCreds *AWSStaticCreds) NewLambdaClient() (*lambda.Client, error) {
	cfg, err := staticCreds.NewAWSConfigFromEnvOrFlags()
	if err != nil {
		return nil, err
	}
	return lambda.NewFromConfig(cfg), nil
}

// LambdaAPI is the interface for AWS Lambda operations used by this package.
// The real *lambda.Client satisfies this implicitly.
type LambdaAPI interface {
	ListFunctions(ctx context.Context, params *lambda.ListFunctionsInput, optFns ...func(*lambda.Options)) (*lambda.ListFunctionsOutput, error)
	GetFunctionConfiguration(ctx context.Context, params *lambda.GetFunctionConfigurationInput, optFns ...func(*lambda.Options)) (*lambda.GetFunctionConfigurationOutput, error)
}

// defaultNewLambdaClient creates a real Lambda client from credentials.
func defaultNewLambdaClient(creds *AWSStaticCreds) (LambdaAPI, error) {
	return creds.NewLambdaClient()
}

// NewLambdaClientFunc is the factory used by GetLambdaPackageData to create a
// LambdaAPI client. Tests can replace this to inject a FakeLambdaClient.
var NewLambdaClientFunc = defaultNewLambdaClient

// ResetLambdaClientFactory restores the default (real AWS) client factory.
func ResetLambdaClientFactory() {
	NewLambdaClientFunc = defaultNewLambdaClient
}
