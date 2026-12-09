package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	ecsTypes "github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
)

// ECSClustersAPI is the subset of the ECS client used to list clusters.
type ECSClustersAPI interface {
	ListClusters(ctx context.Context, params *ecs.ListClustersInput, optFns ...func(*ecs.Options)) (*ecs.ListClustersOutput, error)
	DescribeClusters(ctx context.Context, params *ecs.DescribeClustersInput, optFns ...func(*ecs.Options)) (*ecs.DescribeClustersOutput, error)
}

// ECSServicesAPI is the subset of AWS ECS operations used when listing and
// describing services in a cluster. The real *ecs.Client satisfies this
// implicitly.
type ECSServicesAPI interface {
	ListServices(ctx context.Context, params *ecs.ListServicesInput, optFns ...func(*ecs.Options)) (*ecs.ListServicesOutput, error)
	DescribeServices(ctx context.Context, params *ecs.DescribeServicesInput, optFns ...func(*ecs.Options)) (*ecs.DescribeServicesOutput, error)
}

// ECSWorkloadsAPI provides the ECS operations shared by both snapshot formats.
type ECSWorkloadsAPI interface {
	ECSClustersAPI
	ECSServicesAPI
	ECSTasksAPI
}

// getFilteredECSClusters fetches a filtered set of ECS clusters recursively (50 at a time) and returns a list of ecs Clusters
// and the number of clusters listed before filtering.
// clusterFilter is pre-compiled by the caller, so its regex patterns are not re-compiled per cluster or per page
func getFilteredECSClusters(client ECSClustersAPI, allClusters *[]ecsTypes.Cluster,
	clusterFilter *filters.CompiledResourceFilter, nextToken *string, logger *logger.Logger) (*[]ecsTypes.Cluster, int, error) {
	listClustersOutput, err := client.ListClusters(context.TODO(), &ecs.ListClustersInput{NextToken: nextToken})
	if err != nil {
		return allClusters, 0, err
	}

	describeClustersOutput, err := client.DescribeClusters(context.TODO(), &ecs.DescribeClustersInput{Clusters: listClustersOutput.ClusterArns})
	if err != nil {
		return allClusters, 0, err
	}
	listed := len(describeClustersOutput.Clusters)

	if !clusterFilter.IsSet() {
		logger.Info("all ECS clusters in the AWS account will be scanned")
	}
	*allClusters, err = appendMatchingECSResources(*allClusters, describeClustersOutput.Clusters, clusterFilter, ecsClusterName)
	if err != nil {
		return allClusters, listed, err
	}

	if listClustersOutput.NextToken != nil {
		_, listedOnLaterPages, err := getFilteredECSClusters(client, allClusters, clusterFilter, listClustersOutput.NextToken, logger)
		listed += listedOnLaterPages
		if err != nil {
			return allClusters, listed, err
		}
	}
	if clusterFilter.IsSet() {
		logger.Info("the following ECS clusters will be scanned: %v", ecsResourceNames(*allClusters, ecsClusterName))
	}
	return allClusters, listed, nil
}

// getFilteredECSServicesInCluster fetches a filtered set of ECS services recursively (10 at a time) and returns a list of ecs Services
// and the number of services listed before filtering.
// serviceFilter is pre-compiled by the caller, so its regex patterns are not re-compiled per service, per page or per cluster
func getFilteredECSServicesInCluster(client ECSServicesAPI, cluster string, allServices *[]ecsTypes.Service, serviceFilter *filters.CompiledResourceFilter,
	nextToken *string, logger *logger.Logger) (*[]ecsTypes.Service, int, error) {
	described, continuation, err := readECSServicePage(client, cluster, nextToken)
	if err != nil {
		return allServices, 0, err
	}
	if described == nil {
		return allServices, 0, nil
	}
	listed := len(described.Services)

	if !serviceFilter.IsSet() {
		logger.Info("all ECS services in cluster [%s] will be scanned", cluster)
	}
	*allServices, err = appendMatchingECSResources(*allServices, described.Services, serviceFilter, ecsServiceName)
	if err != nil {
		return allServices, listed, err
	}

	if continuation != nil {
		_, listedOnLaterPages, err := getFilteredECSServicesInCluster(client, cluster, allServices, serviceFilter, continuation, logger)
		listed += listedOnLaterPages
		if err != nil {
			return allServices, listed, err
		}
	}
	if serviceFilter.IsSet() {
		logger.Info("the following ECS services in cluster [%s] will be scanned: %v", cluster, ecsResourceNames(*allServices, ecsServiceName))
	}
	return allServices, listed, nil
}

func readECSServicePage(client ECSServicesAPI, cluster string, nextToken *string) (*ecs.DescribeServicesOutput, *string, error) {
	listed, err := client.ListServices(context.TODO(), &ecs.ListServicesInput{
		Cluster:   aws.String(cluster),
		NextToken: nextToken,
	})
	if err != nil {
		return nil, nil, err
	}
	// AWS rejects DescribeServices with an empty Services list. An empty
	// ListServices page terminates the scan without a describe request.
	if len(listed.ServiceArns) == 0 {
		return nil, nil, nil
	}
	described, err := client.DescribeServices(context.TODO(), &ecs.DescribeServicesInput{
		Cluster:  aws.String(cluster),
		Services: listed.ServiceArns,
	})
	return described, listed.NextToken, err
}

func appendMatchingECSResources[T any](selected, resources []T, filter *filters.CompiledResourceFilter, name func(T) string) ([]T, error) {
	if !filter.IsSet() {
		return append(selected, resources...), nil
	}
	for _, resource := range resources {
		included, err := filter.ShouldInclude(name(resource))
		if err != nil {
			return selected, err
		}
		if included {
			selected = append(selected, resource)
		}
	}
	return selected, nil
}

func ecsResourceNames[T any](resources []T, name func(T) string) []string {
	names := make([]string, len(resources))
	for i, resource := range resources {
		names[i] = name(resource)
	}
	return names
}

func ecsClusterName(cluster ecsTypes.Cluster) string {
	return *cluster.ClusterName
}

func ecsServiceName(service ecsTypes.Service) string {
	return *service.ServiceName
}
