package aws

import (
	"slices"
	"time"

	ecsTypes "github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

func (suite *AWSTestSuite) TestNewEcsTaskData() {
	taskARN := ""
	cluster := "foo"
	service := "bar"
	startedAt := time.Now()
	task := ecsTypes.Task{TaskArn: &taskARN, StartedAt: &startedAt}
	expected := &EcsTaskData{
		TaskArn:   taskARN,
		Cluster:   cluster,
		Service:   service,
		Digests:   map[string]string{},
		StartedAt: startedAt.Unix(),
	}
	got := newECSTaskData(task, cluster, service)
	require.Equal(suite.T(), expected, got)
}

// TestGetEcsTasksData exercises the SDK wiring against real AWS. The cases that
// expect a successful response require credentials supplied by the environment.
func (suite *AWSTestSuite) TestGetEcsTasksData() {
	for _, t := range slices.Concat(
		ecsConnectionCases(),
		ecsClusterFilterCases(),
		ecsServiceFilterCases(),
	) {
		suite.Run(t.name, func() {
			skipIfCredsUnset(suite.T(), t.requireEnvVars, t.creds)
			if t.clusterFilter == nil {
				t.clusterFilter = new(filters.ResourceFilterOptions)
			}
			if t.serviceFilter == nil {
				t.serviceFilter = new(filters.ResourceFilterOptions)
			}
			data, err := t.creds.GetEcsTasksData(t.clusterFilter, t.serviceFilter, logger.NewStandardLogger())
			require.False(suite.T(), (err != nil) != t.wantErr,
				"GetEcsTasksData() error = %v, wantErr %v", err, t.wantErr)
			if !t.wantErr {
				require.GreaterOrEqual(suite.T(), len(data), t.minNumberOfArtifacts)
			}
		})
	}
}

type ecsTasksTestCase struct {
	name                 string
	requireEnvVars       bool // indicates that a test case needs real credentials from env vars
	creds                *AWSStaticCreds
	clusterFilter        *filters.ResourceFilterOptions
	serviceFilter        *filters.ResourceFilterOptions
	minNumberOfArtifacts int
	wantErr              bool
}

func ecsConnectionCases() []ecsTasksTestCase {
	return []ecsTasksTestCase{
		{
			name: "invalid credentials causes an error",
			creds: &AWSStaticCreds{
				Region:          "eu-central-1",
				AccessKeyID:     "ssss",
				SecretAccessKey: "ssss",
			},
			clusterFilter: &filters.ResourceFilterOptions{IncludeNames: []string{"merkely"}},
			wantErr:       true,
		},
		{
			name: "can get ECS data without any filters",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			minNumberOfArtifacts: 1,
			requireEnvVars:       true,
		},
		{
			name: "can get ECS data with cluster name alone",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			clusterFilter:        &filters.ResourceFilterOptions{IncludeNames: []string{"merkely"}},
			minNumberOfArtifacts: 1,
			requireEnvVars:       true,
		},
		{
			name: "providing the wrong region finds 0 artifacts",
			creds: &AWSStaticCreds{
				Region: "ap-south-1",
			},
			clusterFilter:        &filters.ResourceFilterOptions{IncludeNames: []string{"merkely"}},
			minNumberOfArtifacts: 0,
			requireEnvVars:       true,
		},
	}
}

func ecsClusterFilterCases() []ecsTasksTestCase {
	return []ecsTasksTestCase{
		{
			name: "can get ECS data with exclude names",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			clusterFilter:        &filters.ResourceFilterOptions{ExcludeNames: []string{"slackapp"}},
			minNumberOfArtifacts: 1,
			requireEnvVars:       true,
		},
		{
			name: "can get ECS data with exclude names regex",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			clusterFilter:        &filters.ResourceFilterOptions{ExcludeNamesRegex: []string{"slack.*"}},
			minNumberOfArtifacts: 1,
			requireEnvVars:       true,
		},
		{
			name: "can get ECS data with cluster names regex",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			clusterFilter:        &filters.ResourceFilterOptions{IncludeNamesRegex: []string{"^merk.*"}},
			minNumberOfArtifacts: 1,
			requireEnvVars:       true,
		},
	}
}

func ecsServiceFilterCases() []ecsTasksTestCase {
	return []ecsTasksTestCase{
		{
			name: "can get ECS data with service names",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			clusterFilter:        &filters.ResourceFilterOptions{IncludeNames: []string{"merkely"}},
			serviceFilter:        &filters.ResourceFilterOptions{IncludeNames: []string{"kosli"}},
			minNumberOfArtifacts: 1,
			requireEnvVars:       true,
		},
		{
			name: "can get ECS data with service names regex",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			clusterFilter:        &filters.ResourceFilterOptions{IncludeNames: []string{"merkely"}},
			serviceFilter:        &filters.ResourceFilterOptions{IncludeNamesRegex: []string{"^kos.*"}},
			minNumberOfArtifacts: 1,
			requireEnvVars:       true,
		},
		{
			name: "can get ECS data with service names regex",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			clusterFilter:        &filters.ResourceFilterOptions{IncludeNames: []string{"merkely"}},
			serviceFilter:        &filters.ResourceFilterOptions{IncludeNamesRegex: []string{"^kos.*"}},
			minNumberOfArtifacts: 1,
			requireEnvVars:       true,
		},
		{
			name: "can get ECS data with exclude service names",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			clusterFilter:        &filters.ResourceFilterOptions{IncludeNames: []string{"merkely"}},
			serviceFilter:        &filters.ResourceFilterOptions{ExcludeNames: []string{"kosli"}},
			minNumberOfArtifacts: 0,
			requireEnvVars:       true,
		},
		{
			name: "can get ECS data with exclude service names regex",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			clusterFilter:        &filters.ResourceFilterOptions{IncludeNames: []string{"merkely"}},
			serviceFilter:        &filters.ResourceFilterOptions{ExcludeNamesRegex: []string{"^kos.*"}},
			minNumberOfArtifacts: 0,
			requireEnvVars:       true,
		},
	}
}
