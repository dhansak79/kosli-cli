package aws

import (
	"fmt"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/ecs"
	ecsTypes "github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
)

// NewECSClient returns a new ECS API client
func (staticCreds *AWSStaticCreds) NewECSClient() (*ecs.Client, error) {
	cfg, err := staticCreds.NewAWSConfigFromEnvOrFlags()
	if err != nil {
		return nil, err
	}
	return ecs.NewFromConfig(cfg), nil
}

// GetEcsTasksData returns a list of tasks data for an ECS cluster or service
func (staticCreds *AWSStaticCreds) GetEcsTasksData(clusterFilter, serviceFilter *filters.ResourceFilterOptions, logger *logger.Logger) ([]*EcsTaskData, error) {
	allTasksData := []*EcsTaskData{}
	client, err := staticCreds.NewECSClient()
	if err != nil {
		return allTasksData, fmt.Errorf("failed to create ECS client: %w", err)
	}

	// compile the filter patterns once, instead of once per cluster and per service
	compiledClusterFilter := clusterFilter.Compile()
	compiledServiceFilter := serviceFilter.Compile()

	filteredClusters, listedClusters, err := getFilteredECSClusters(client, &[]ecsTypes.Cluster{}, compiledClusterFilter, nil, logger)
	if err != nil {
		return allTasksData, fmt.Errorf("failed to filter ECS clusters: %w", err)
	}
	compiledClusterFilter.WarnIfLeftOutAll(listedClusters, len(*filteredClusters), "ECS clusters", logger)

	var (
		wg    sync.WaitGroup
		mutex sync.Mutex
		// summed across clusters, so a service filter that matches in one cluster does not warn
		listedServices, keptServices int
	)
	errChan := make(chan error, len(*filteredClusters))

	for _, cluster := range *filteredClusters {
		wg.Go(func() {
			snapshot, err := scanECSCluster(client, *cluster.ClusterName, compiledServiceFilter, logger)
			if err != nil {
				errChan <- err
				return
			}

			mutex.Lock()
			listedServices += snapshot.listedServices
			keptServices += snapshot.keptServices
			allTasksData = append(allTasksData, snapshot.tasks...)
			mutex.Unlock()
		})
	}

	wg.Wait()
	close(errChan)

	for err := range errChan {
		return allTasksData, err
	}
	compiledServiceFilter.WarnIfLeftOutAll(listedServices, keptServices, "ECS services in the scanned clusters", logger)

	return allTasksData, nil
}

type ecsClusterSnapshot struct {
	tasks          []*EcsTaskData
	listedServices int
	keptServices   int
}

func scanECSCluster(client ECSWorkloadsAPI, clusterName string, serviceFilter *filters.CompiledResourceFilter, logger *logger.Logger) (ecsClusterSnapshot, error) {
	filteredServices, listed, err := getFilteredECSServicesInCluster(client, clusterName, &[]ecsTypes.Service{}, serviceFilter, nil, logger)
	if err != nil {
		return ecsClusterSnapshot{}, fmt.Errorf("failed to filter ECS services in cluster %s: %w", clusterName, err)
	}
	tasks, err := getTasksDataInClusterService(client, clusterName, *filteredServices, logger)
	if err != nil {
		return ecsClusterSnapshot{}, fmt.Errorf("failed to get tasks data in cluster %s: %w", clusterName, err)
	}
	return ecsClusterSnapshot{tasks: tasks, listedServices: listed, keptServices: len(*filteredServices)}, nil
}
