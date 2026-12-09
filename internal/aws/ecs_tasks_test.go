package aws

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	ecsTypes "github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

func TestGetTasksDataInClusterServicePaginates(t *testing.T) {
	first := billingTask(billingContainer(billingImage, billingSha))
	pending := ecsTypes.Task{TaskArn: aws.String("pending"), LastStatus: aws.String("PENDING")}
	last := billingTask(
		ecsTypes.Container{Name: aws.String("guardduty"), ImageDigest: aws.String("sha256:" + guarddutySha)},
		ecsTypes.Container{Image: aws.String(datadogImage)},
		ecsTypes.Container{Image: aws.String(logRouterImage)},
	)
	last.TaskArn = aws.String(billingNextTaskArn)
	client := &ecsTaskPageClient{
		FakeECSClient: FakeECSClient{TaskPages: [][]ecsTypes.Task{{first, pending}, {}, {last}}},
	}

	tasks, err := getTasksDataInClusterService(client, "prod", []ecsTypes.Service{billingService()}, logger.NewStandardLogger())

	require.NoError(t, err)
	require.Equal(t, []*EcsTaskData{
		{
			TaskArn:   billingTaskArn,
			Cluster:   "prod",
			Service:   "billing",
			StartedAt: billingStartedAt.Unix(),
			Digests:   map[string]string{billingImage: billingSha},
		},
		{
			TaskArn:   billingNextTaskArn,
			Cluster:   "prod",
			Service:   "billing",
			StartedAt: billingStartedAt.Unix(),
			Digests:   map[string]string{"guardduty": guarddutySha, datadogImage: datadogSha, logRouterImage: ""},
		},
	}, tasks)
	require.Equal(t, []ecs.ListTasksInput{
		{Cluster: aws.String("prod"), ServiceName: aws.String("billing")},
		{Cluster: aws.String("prod"), ServiceName: aws.String("billing"), NextToken: aws.String("page-1")},
		{Cluster: aws.String("prod"), ServiceName: aws.String("billing"), NextToken: aws.String("page-2")},
	}, client.listRequests)
	require.Equal(t, []ecs.DescribeTasksInput{
		{Cluster: aws.String("prod"), Tasks: []string{billingTaskArn, "pending"}},
		{Cluster: aws.String("prod"), Tasks: []string{billingNextTaskArn}},
	}, client.describeRequests)
}

func TestGetTasksDataInClusterServiceReturnsPageErrors(t *testing.T) {
	requestErr := errors.New("ECS request failed")
	tests := []struct {
		name             string
		failListToken    string
		failDescribeTask string
	}{
		{name: "listing a later page", failListToken: "page-2"},
		{name: "describing a later page", failDescribeTask: "third"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			first := billingTask(billingContainer(billingImage, billingSha))
			second, third := first, first
			second.TaskArn = aws.String("second")
			third.TaskArn = aws.String("third")
			client := &ecsTaskPageClient{
				FakeECSClient:    FakeECSClient{TaskPages: [][]ecsTypes.Task{{first}, {second}, {third}}},
				failListToken:    tt.failListToken,
				failDescribeTask: tt.failDescribeTask,
				requestErr:       requestErr,
			}

			tasks, err := getTasksDataInClusterService(client, "prod", []ecsTypes.Service{billingService()}, logger.NewStandardLogger())

			require.ErrorIs(t, err, requestErr)
			// The original scan keeps its first page and discards the results
			// from continuation pages if any of those requests fail.
			require.Len(t, tasks, 1)
			require.Equal(t, billingTaskArn, tasks[0].TaskArn)
		})
	}
}

func TestGetTasksDataInClusterServiceCollectsEveryService(t *testing.T) {
	task := billingTask(billingContainer(billingImage, billingSha))
	client := &FakeECSClient{TaskPages: [][]ecsTypes.Task{{task}}}
	services := []ecsTypes.Service{billingService(), {ServiceName: aws.String("payments")}}

	tasks, err := getTasksDataInClusterService(client, "prod", services, logger.NewStandardLogger())

	require.NoError(t, err)
	require.Len(t, tasks, 2)
	require.ElementsMatch(t, []string{"billing", "payments"}, []string{tasks[0].Service, tasks[1].Service})
}

// ecsTaskPageClient records one service scan and can fail one chosen request.
// Each test uses a single service, so its requests run in page order.
type ecsTaskPageClient struct {
	FakeECSClient
	listRequests     []ecs.ListTasksInput
	describeRequests []ecs.DescribeTasksInput
	failListToken    string
	failDescribeTask string
	requestErr       error
}

func (f *ecsTaskPageClient) ListTasks(ctx context.Context, input *ecs.ListTasksInput, opts ...func(*ecs.Options)) (*ecs.ListTasksOutput, error) {
	f.listRequests = append(f.listRequests, *input)
	if input.NextToken != nil && *input.NextToken == f.failListToken {
		return nil, f.requestErr
	}
	return f.FakeECSClient.ListTasks(ctx, input, opts...)
}

func (f *ecsTaskPageClient) DescribeTasks(ctx context.Context, input *ecs.DescribeTasksInput, opts ...func(*ecs.Options)) (*ecs.DescribeTasksOutput, error) {
	f.describeRequests = append(f.describeRequests, *input)
	if len(input.Tasks) > 0 && input.Tasks[0] == f.failDescribeTask {
		return nil, f.requestErr
	}
	return f.FakeECSClient.DescribeTasks(ctx, input, opts...)
}
