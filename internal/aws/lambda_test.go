package aws

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

func (suite *AWSTestSuite) TestFormatLambdaLastModified() {
	for _, t := range []struct {
		name         string
		lastModified string
		want         time.Time
		wantErr      bool
	}{
		{
			name:         "valid last modified get converted",
			lastModified: "2023-01-22T15:04:05.000+0000",
		},
		{
			name:         "invalid format causes an error",
			lastModified: "2023-01-22",
			wantErr:      true,
		},
	} {
		suite.Run(t.name, func() {
			got, err := formatLambdaLastModified(t.lastModified)
			require.False(suite.T(), (err != nil) != t.wantErr,
				"formatLambdaLastModified() error = %v, wantErr %v", err, t.wantErr)
			if !t.wantErr {
				date, err := time.Parse("2006-01-02T15:04:05.000+0000", t.lastModified)
				require.NoError(suite.T(), err)
				require.Equal(suite.T(), date, got)
			}
		})
	}
}

func (suite *AWSTestSuite) TestDecodeLambdaFingerprint() {
	for _, t := range []struct {
		name              string
		base64Fingerprint string
		wantFingerprint   string
		wantErr           bool
	}{
		{
			name:              "valid base64 fingerprint gets decoded and converted",
			base64Fingerprint: "16ikLdccyKitxEizXiYBnXQUOkf2Y49MagwOKmTykdg=",
			wantFingerprint:   "d7a8a42dd71cc8a8adc448b35e26019d74143a47f6638f4c6a0c0e2a64f291d8",
		},
		{
			name:              "invalid base64 string causes an error",
			base64Fingerprint: "2023-01-22",
			wantErr:           true,
		},
	} {
		suite.Run(t.name, func() {
			got, err := decodeBase64Sha256(t.base64Fingerprint)
			require.False(suite.T(), (err != nil) != t.wantErr,
				"decodeBase64Sha256() error = %v, wantErr %v", err, t.wantErr)
			if !t.wantErr {
				require.Equal(suite.T(), t.wantFingerprint, got)
			}
		})
	}
}

func (suite *AWSTestSuite) TestProcessOneLambdaFunc() {
	const (
		base64Fingerprint = "16ikLdccyKitxEizXiYBnXQUOkf2Y49MagwOKmTykdg="
		hexFingerprint    = "d7a8a42dd71cc8a8adc448b35e26019d74143a47f6638f4c6a0c0e2a64f291d8"
		lastModified      = "2024-01-15T10:30:00.000+0000"
		functionName      = "my-func"
	)
	for _, t := range []struct {
		name            string
		packageType     types.PackageType
		codeSha256      string
		wantFingerprint string
		wantErr         bool
	}{
		{
			name:            "a Zip function fingerprint is decoded from base64",
			packageType:     types.PackageTypeZip,
			codeSha256:      base64Fingerprint,
			wantFingerprint: hexFingerprint,
		},
		{
			name:            "an Image function fingerprint is used as reported",
			packageType:     types.PackageTypeImage,
			codeSha256:      hexFingerprint,
			wantFingerprint: hexFingerprint,
		},
		{
			name:            "a package type the SDK does not know yet is not decoded",
			packageType:     types.PackageType("Wasm"),
			codeSha256:      hexFingerprint,
			wantFingerprint: hexFingerprint,
		},
		{
			name:        "a Zip function with a non-base64 fingerprint causes an error",
			packageType: types.PackageTypeZip,
			codeSha256:  "2023-01-22",
			wantErr:     true,
		},
	} {
		suite.Run(t.name, func() {
			got, err := processOneLambdaFunc(&lambda.GetFunctionConfigurationOutput{
				LastModified: aws.String(lastModified),
				CodeSha256:   aws.String(t.codeSha256),
				FunctionName: aws.String(functionName),
				PackageType:  t.packageType,
			})
			require.False(suite.T(), (err != nil) != t.wantErr,
				"processOneLambdaFunc() error = %v, wantErr %v", err, t.wantErr)
			if !t.wantErr {
				require.Equal(suite.T(), t.wantFingerprint, got.Digests[functionName])
				want, err := time.Parse("2006-01-02T15:04:05.000+0000", lastModified)
				require.NoError(suite.T(), err)
				require.Equal(suite.T(), want.Unix(), got.LastModifiedTimestamp)
			}
		})
	}
}

func (suite *AWSTestSuite) TestGetLambdaPackageDataFromClient() {
	// base64-encoded SHA256 that decodes to a known hex fingerprint
	zipCodeSha256 := "Mh48OOkSYuXHLfS9QF6bF3tvTXUOGvC3jKLiuF1vkbQ="
	expectedZipFingerprint := "321e3c38e91262e5c72df4bd405e9b177b6f4d750e1af0b78ca2e2b85d6f91b4"
	// Image package types use the raw CodeSha256 (not base64-decoded)
	imageCodeSha256 := "e908950659e56bb886acbb0ecf9b8f38bf6e0382ede71095e166269ee4db601e"
	lastModified := "2024-01-15T10:30:00.000+0000"
	zipFunction := types.FunctionConfiguration{
		FunctionName: aws.String("zip-func"),
		CodeSha256:   &zipCodeSha256,
		LastModified: &lastModified,
		PackageType:  types.PackageTypeZip,
	}
	imageFunction := types.FunctionConfiguration{
		FunctionName: aws.String("image-func"),
		CodeSha256:   &imageCodeSha256,
		LastModified: &lastModified,
		PackageType:  types.PackageTypeImage,
	}
	failingFunction := zipFunction
	failingFunction.FunctionName = aws.String("will-fail")

	for _, t := range []struct {
		name            string
		client          *FakeLambdaClient
		expectedDigests map[string]string // functionName -> fingerprint
		wantErr         bool
	}{
		{
			name:            "single Zip function returns decoded fingerprint",
			client:          &FakeLambdaClient{Functions: []types.FunctionConfiguration{zipFunction}},
			expectedDigests: map[string]string{"zip-func": expectedZipFingerprint},
		},
		{
			name:            "single Image function returns raw CodeSha256",
			client:          &FakeLambdaClient{Functions: []types.FunctionConfiguration{imageFunction}},
			expectedDigests: map[string]string{"image-func": imageCodeSha256},
		},
		{
			name:   "multiple functions processed concurrently",
			client: &FakeLambdaClient{Functions: []types.FunctionConfiguration{zipFunction, imageFunction}},
			expectedDigests: map[string]string{
				"zip-func":   expectedZipFingerprint,
				"image-func": imageCodeSha256,
			},
		},
		{
			name:            "empty function list returns empty result",
			client:          &FakeLambdaClient{Functions: []types.FunctionConfiguration{}},
			expectedDigests: map[string]string{},
		},
		{
			name: "GetFunctionConfiguration error propagates",
			client: &FakeLambdaClient{
				Functions:                   []types.FunctionConfiguration{failingFunction},
				GetFunctionConfigurationErr: fmt.Errorf("simulated AWS error"),
			},
			wantErr: true,
		},
	} {
		suite.Run(t.name, func() {
			data, err := getLambdaPackageDataFromClient(t.client, &filters.ResourceFilterOptions{}, logger.NewStandardLogger())
			if t.wantErr {
				require.Error(suite.T(), err)
				return
			}
			require.NoError(suite.T(), err)

			gotDigests := map[string]string{}
			for _, d := range data {
				maps.Copy(gotDigests, d.Digests)
			}
			require.Equal(suite.T(), t.expectedDigests, gotDigests)
		})
	}
}

func (suite *AWSTestSuite) TestGetLambdaPackageDataFromClientWarnsWhenFiltersLeaveOutEveryFunction() {
	const warning = "the include/exclude filters left out all 3 lambda functions"
	for _, t := range []struct {
		name     string
		filter   *filters.ResourceFilterOptions
		wantWarn bool
	}{
		{name: "warns when no function across the pages matches", filter: &filters.ResourceFilterOptions{IncludeNames: []string{"alhpa"}}, wantWarn: true},
		{name: "no warning when a function on a later page matches", filter: &filters.ResourceFilterOptions{IncludeNames: []string{"gamma"}}},
		{name: "no warning without a filter", filter: &filters.ResourceFilterOptions{}},
	} {
		suite.Run(t.name, func() {
			client := fakeLambdaClientWithFunctions("alpha", "beta", "gamma")
			client.PageSize = 2
			// the fake's CodeSha256 is not base64, which only an Image package accepts
			for i := range client.Functions {
				client.Functions[i].PackageType = types.PackageTypeImage
			}
			var warnings bytes.Buffer
			_, err := getLambdaPackageDataFromClient(client, t.filter, logger.NewLogger(io.Discard, &warnings, false))
			require.NoError(suite.T(), err)
			if t.wantWarn {
				require.Contains(suite.T(), warnings.String(), warning)
				return
			}
			require.NotContains(suite.T(), warnings.String(), warning)
		})
	}
}
