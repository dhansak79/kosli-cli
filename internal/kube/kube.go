package kube

import (
	"fmt"

	"k8s.io/client-go/kubernetes"
	_ "k8s.io/client-go/plugin/pkg/client/auth"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

const (
	clientQPS   = 50
	clientBurst = 100
)

type K8SConnection struct {
	*kubernetes.Clientset
}

// NewK8sClientSet creates a k8s clientset
// if the kubeconfigPath is empty, it attempts to get an in-cluster client
func NewK8sClientSet(kubeconfigPath string) (*K8SConnection, error) {
	config, err := loadKubeConfig(kubeconfigPath)
	if err != nil {
		return nil, err
	}

	// set the QPS and burst for the config to control the rate of requests to the API server
	//  defaults are 5 QPS and 10 burst which is too low for large clusters
	config.QPS = clientQPS
	config.Burst = clientBurst

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}

	return &K8SConnection{clientset}, nil
}

func loadKubeConfig(path string) (*rest.Config, error) {
	if path != "" {
		config, err := clientcmd.BuildConfigFromFlags("", path)
		if err != nil {
			return nil, fmt.Errorf("could not build config from flags: %v ", err)
		}
		return config, nil
	}

	config, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("could not build config from inside the cluster: %v ", err)
	}
	return config, nil
}
