package kube

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
	"golang.org/x/sync/errgroup"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// GetPodsData lists pods in the target namespace(s) of a target cluster and creates a list of
// PodData objects for them
func (clientset *K8SConnection) GetPodsData(filter *filters.ResourceFilterOptions, logger *logger.Logger) ([]*PodData, error) {
	pods, err := clientset.listPods(filter, logger)
	if err != nil {
		return []*PodData{}, err
	}
	return ProcessPods(pods, logger)
}

// listPods lists the pods in the namespaces the filter keeps, or on the
// whole cluster when the filter names none.
func (clientset *K8SConnection) listPods(filter *filters.ResourceFilterOptions, logger *logger.Logger) ([]corev1.Pod, error) {
	if !filter.IsSet() {
		return clientset.listClusterPods()
	}
	namespaces, err := clientset.filterNamespaces(filter, logger)
	if err != nil {
		return nil, fmt.Errorf("could not filter namespaces: %v ", err)
	}
	logger.Info("scanning the following namespaces: %v ", namespaces)
	return clientset.listPodsInNamespaces(namespaces)
}

func (clientset *K8SConnection) listClusterPods() ([]corev1.Pod, error) {
	list, err := clientset.Clientset.CoreV1().Pods("").List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("could not list pods on cluster scope: %v ", err)
	}
	return list.Items, nil
}

func (clientset *K8SConnection) listPodsInNamespaces(namespaces []string) ([]corev1.Pod, error) {
	group, ctx := errgroup.WithContext(context.Background())
	// Keep concurrent API requests slightly below the client's QPS to avoid throttling.
	group.SetLimit((clientBurst / 2) - 1)
	var pods []corev1.Pod
	var mutex sync.Mutex
	for _, namespace := range namespaces {
		group.Go(func() error {
			// Once a request fails, workers that have yet to start can skip their lists.
			if ctx.Err() != nil {
				return nil
			}
			items, err := clientset.getPodsInNamespace(namespace)
			if err != nil {
				return err
			}
			mutex.Lock()
			pods = append(pods, items...)
			mutex.Unlock()
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	return pods, nil
}

// filterNamespaces filters a super set of namespaces by including or excluding a subset of namespaces using regex patterns.
func (clientset *K8SConnection) filterNamespaces(filter *filters.ResourceFilterOptions, logger *logger.Logger) ([]string, error) {
	if len(filter.IncludeNamesRegex) == 0 && len(filter.ExcludeNamesRegex) == 0 {
		if len(filter.IncludeNames) > 0 {
			// cloned for the same reason Compile clones them: the caller keeps the
			// options, and the result must not alias a slice they can still change
			return slices.Clone(filter.IncludeNames), nil
		}
	}
	result := []string{}
	// get all namespaces in the cluster
	nsList, err := clientset.GetClusterNamespaces()
	if err != nil {
		return result, err
	}

	for _, ns := range nsList {
		result = append(result, ns.Name)
	}
	if !filter.IsSet() {
		return result, nil
	}
	return selectNamespaces(result, filter, logger)
}

// selectNamespaces returns the names that filter includes, in the order given.
func selectNamespaces(names []string, filter *filters.ResourceFilterOptions, logger *logger.Logger) ([]string, error) {
	// compile the filter patterns once, instead of once per namespace
	compiledFilter := filter.Compile()

	selected := []string{}
	for _, name := range names {
		included, err := compiledFilter.ShouldInclude(name)
		if err != nil {
			return selected, err
		}
		if included {
			selected = append(selected, name)
		}
	}
	compiledFilter.WarnIfLeftOutAll(len(names), len(selected), "namespaces in the cluster", logger)
	return selected, nil
}

// getPodsInNamespace get pods in a specific namespace in a cluster
func (clientset *K8SConnection) getPodsInNamespace(namespace string) ([]corev1.Pod, error) {
	ctx := context.Background()
	podlist, err := clientset.Clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return []corev1.Pod{}, fmt.Errorf("could not list pods on namespace %s: %v ", namespace, err)
	}
	return podlist.Items, nil
}

// GetClusterNamespaces gets a namespace list from the cluster
func (clientset *K8SConnection) GetClusterNamespaces() ([]corev1.Namespace, error) {
	ctx := context.Background()

	namespaces, err := clientset.Clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return []corev1.Namespace{}, fmt.Errorf("could not list namespaces on cluster scope: %v ", err)
	}

	return namespaces.Items, nil
}
