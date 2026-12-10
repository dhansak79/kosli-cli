package digest

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (suite *DigestTestSuite) TestExtractImageDigestFromRepoDigest() {
	for _, t := range repoDigestCases() {
		suite.Run(t.name, func() {
			actual, err := extractImageDigestFromRepoDigest(t.imageID, t.repoDigests)
			if t.wantError {
				require.Error(suite.T(), err)
				return
			}
			require.NoError(suite.T(), err)
			assert.Equal(suite.T(), t.wantSHA256, actual)
		})
	}
}

type repoDigestCase struct {
	name        string
	imageID     string
	repoDigests []string
	wantSHA256  string
	wantError   bool
}

func repoDigestCases() []repoDigestCase {
	const firstDigest = "afcc7f1ac1b49db317a7196c902e61c6c3c4607d63599ee1a82d702d249a0ccb"
	const alpineDigest = "e15947432b813e8ffa90165da919953e2ce850bef511a0ad1287d7cb86de84b5"
	const exampleRepo = "example@sha256:" + firstDigest
	alpineRepos := []string{
		"alpine@sha256:" + alpineDigest,
		"localhost:5001/local-registry/alpine@sha256:" + firstDigest,
	}

	return []repoDigestCase{
		{
			name:        "empty image ID should cause an error",
			imageID:     "",
			repoDigests: []string{exampleRepo},
			wantError:   true,
		},
		{
			name:        "empty repoDigests should cause an error",
			imageID:     "example",
			repoDigests: []string{},
			wantError:   true,
		},
		{
			name:        "if repoDigests has only item, the digest is returned from it",
			imageID:     "example",
			repoDigests: []string{exampleRepo},
			wantSHA256:  firstDigest,
		},
		{
			name:    "if imageID is an ID (not a name), the returned digest is the first item in repoDigests",
			imageID: "12adea71a33bcce0925f5b2e951992cc2d8b69f4051122e93d5c35000e9b9e28",
			repoDigests: []string{
				exampleRepo,
				"internal.registry.example.com:5000/example@sha256:b69959407d21e8a062e0416bf13405bb2b71ed7a84dde4158ebafacfa06f5578",
			},
			wantSHA256: firstDigest,
		},
		{
			name:        "if repoDigests has multiple items and image ID is a name, the matching digest is returned",
			imageID:     "alpine",
			repoDigests: alpineRepos,
			wantSHA256:  alpineDigest,
		},
		{
			name:        "for dockerhub images, the library prefix does is skipped from the image name",
			imageID:     "library/alpine",
			repoDigests: alpineRepos,
			wantSHA256:  alpineDigest,
		},
		{
			name:        "if the image ID is a name and it contains the sha256, the sha256 is skipped from the image name",
			imageID:     "alpine@sha256:" + alpineDigest,
			repoDigests: alpineRepos,
			wantSHA256:  alpineDigest,
		},
		{
			name:        "if the image ID is a name and it contains the tag, the tag is skipped from the image name",
			imageID:     "alpine:v1",
			repoDigests: alpineRepos,
			wantSHA256:  alpineDigest,
		},
		{
			name:        "when the image name does not have a match in repoDigests, an error is returned",
			imageID:     "example",
			repoDigests: alpineRepos,
			wantError:   true,
		},
	}
}
