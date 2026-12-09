package aws

import (
	"context"
	"strings"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	ecsTypes "github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/kosli-dev/cli/internal/logger"
)

// EcsEnvRequest represents the PUT request body to be sent to kosli from ECS
type EcsEnvRequest struct {
	Artifacts []*EcsTaskData `json:"artifacts"`
}

// EcsTaskData represents the harvested ECS task data
type EcsTaskData struct {
	TaskArn   string            `json:"taskArn"`
	Cluster   string            `json:"cluster_name,omitempty"`
	Service   string            `json:"service_name,omitempty"`
	Digests   map[string]string `json:"digests"`
	StartedAt int64             `json:"creationTimestamp"`
}

func newECSTaskData(task ecsTypes.Task, clusterName, serviceName string) *EcsTaskData {
	return &EcsTaskData{
		TaskArn:   *task.TaskArn,
		Cluster:   clusterName,
		Service:   serviceName,
		Digests:   ecsTaskDigests(task.Containers),
		StartedAt: task.StartedAt.Unix(),
	}
}

// ECSTasksAPI is the subset of AWS ECS operations used when listing and
// describing a service's tasks. The real *ecs.Client satisfies this
// implicitly.
type ECSTasksAPI interface {
	ListTasks(ctx context.Context, params *ecs.ListTasksInput, optFns ...func(*ecs.Options)) (*ecs.ListTasksOutput, error)
	DescribeTasks(ctx context.Context, params *ecs.DescribeTasksInput, optFns ...func(*ecs.Options)) (*ecs.DescribeTasksOutput, error)
}

// getTasksDataInClusterService scans each service concurrently.
func getTasksDataInClusterService(client ECSTasksAPI, clusterName string, services []ecsTypes.Service, logger *logger.Logger) ([]*EcsTaskData, error) {
	tasksData := []*EcsTaskData{}
	var mutex sync.Mutex
	var wg sync.WaitGroup
	errChan := make(chan error, len(services))

	appendTasks := func(tasks []*EcsTaskData) {
		mutex.Lock()
		tasksData = append(tasksData, tasks...)
		mutex.Unlock()
	}

	for _, service := range services {
		wg.Go(func() {
			input := ecs.ListTasksInput{Cluster: aws.String(clusterName), ServiceName: service.ServiceName}
			firstPage, nextToken, err := readECSServiceTaskData(client, &input, logger)
			if err != nil {
				errChan <- err
				return
			}
			appendTasks(firstPage)

			input.NextToken = nextToken
			laterPages, err := readRemainingECSServiceTaskData(client, input, logger)
			if err != nil {
				errChan <- err
				return
			}
			appendTasks(laterPages)
		})
	}

	wg.Wait()
	close(errChan)
	for err := range errChan {
		return tasksData, err
	}
	return tasksData, nil
}

// A continuation contributes results only after all of its pages succeed.
func readRemainingECSServiceTaskData(client ECSTasksAPI, input ecs.ListTasksInput, logger *logger.Logger) ([]*EcsTaskData, error) {
	var data []*EcsTaskData
	for input.NextToken != nil {
		page, nextToken, err := readECSServiceTaskData(client, &input, logger)
		if err != nil {
			return nil, err
		}
		data = append(data, page...)
		input.NextToken = nextToken
	}
	return data, nil
}

func readECSServiceTaskData(client ECSTasksAPI, input *ecs.ListTasksInput, logger *logger.Logger) ([]*EcsTaskData, *string, error) {
	logger.Debug("scanning ECS tasks in service [%s] in cluster [%s]", *input.ServiceName, *input.Cluster)
	tasks, nextToken, err := readECSTaskPage(client, input)
	if err != nil {
		return nil, nil, err
	}

	var data []*EcsTaskData
	for _, task := range tasks {
		if aws.ToString(task.LastStatus) != "RUNNING" {
			continue
		}
		data = append(data, newECSTaskData(task, *input.Cluster, *input.ServiceName))
	}
	return data, nextToken, nil
}

func readECSTaskPage(client ECSTasksAPI, input *ecs.ListTasksInput) ([]ecsTypes.Task, *string, error) {
	listed, err := client.ListTasks(context.Background(), input)
	if err != nil {
		return nil, nil, err
	}
	if len(listed.TaskArns) == 0 {
		return nil, listed.NextToken, nil
	}
	described, err := client.DescribeTasks(context.Background(), &ecs.DescribeTasksInput{
		Cluster: input.Cluster,
		Tasks:   listed.TaskArns,
	})
	if err != nil {
		return nil, nil, err
	}
	return described.Tasks, listed.NextToken, nil
}

func ecsTaskDigests(containers []ecsTypes.Container) map[string]string {
	digests := make(map[string]string, len(containers))
	for _, container := range containers {
		image, digest := ecsImageDigest(container)
		digests[image] = digest
	}
	return digests
}

// ecsImageDigest is the name a container's image is reported under and its
// digest: the one ECS resolved, else the one the image is pinned by, else "".
// The server's oracle expects the same image name and digest in both report formats.
func ecsImageDigest(container ecsTypes.Container) (string, string) {
	imageName := container.Image
	if imageName == nil {
		// some images like AWS Guard Duty don't get an image name from AWS
		// so we default to the container name
		imageName = container.Name
	}
	if container.ImageDigest != nil {
		return *imageName, strings.TrimPrefix(*container.ImageDigest, "sha256:")
	} else if strings.Contains(*imageName, "@sha256:") {
		return *imageName, strings.Split(*imageName, "@sha256:")[1]
	} else {
		return *imageName, ""
	}
}
