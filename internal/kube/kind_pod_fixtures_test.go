package kube

import (
	"context"
	"fmt"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilnet "k8s.io/apimachinery/pkg/util/net"
	"k8s.io/apimachinery/pkg/util/wait"
)

// getPodPayload creates a k8s Pod struct
func (suite *KubeTestSuite) getPodPayload(name string, images []string) *corev1.Pod {
	podContainers := []corev1.Container{}
	for i, image := range images {
		podContainers = append(podContainers, corev1.Container{
			Name:  fmt.Sprintf("container-%d", i),
			Image: image,
		})
	}
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
			Labels: map[string]string{
				"suite": suite.clusterName,
			},
		},
		Spec: corev1.PodSpec{
			Containers: podContainers,
		},
	}
}

// createPod creates a pod in the suite KIND cluster
func (suite *KubeTestSuite) createPod(namespace string, pod *corev1.Pod) {
	ctx := context.Background()
	_, err := suite.clientset.Clientset.CoreV1().Pods(namespace).Create(ctx, pod, metav1.CreateOptions{})
	require.NoErrorf(suite.T(), err, "error creating pod %s", pod.Name)
	err = suite.waitForPodRunning(ctx, pod.Name, namespace)
	require.NoErrorf(suite.T(), err, "error waiting for pod %s to be running in namespace %s", pod.Name, namespace)
}

// waitForPodRunning retries only transient API errors, and stops early on a terminal phase
// since the pod cannot become Running from there.
func (suite *KubeTestSuite) waitForPodRunning(ctx context.Context, name, namespace string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	var lastPhase corev1.PodPhase
	var lastErr error
	err := wait.PollUntilContextCancel(ctx, time.Second, true, func(ctx context.Context) (bool, error) {
		pod, err := suite.clientset.Clientset.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			if isRetryablePodWaitError(err) {
				lastErr = err
				return false, nil
			}
			return false, err
		}
		lastErr = nil
		lastPhase = pod.Status.Phase
		switch lastPhase {
		case corev1.PodRunning:
			return true, nil
		case corev1.PodSucceeded, corev1.PodFailed:
			return false, fmt.Errorf("pod %s/%s reached terminal phase %s", namespace, name, lastPhase)
		}
		return false, nil
	})
	// At the deadline client-go's rate limiter can fail the Get with an error that does not wrap
	// context.DeadlineExceeded, so compare against the deadline itself.
	if deadline, _ := ctx.Deadline(); err != nil && !time.Now().Before(deadline) {
		return fmt.Errorf("pod %s/%s not Running before the deadline (last phase %q, last error: %v): %w",
			namespace, name, lastPhase, lastErr, err)
	}
	return err
}

func isRetryablePodWaitError(err error) bool {
	switch {
	case apierrors.IsNotFound(err), apierrors.IsTimeout(err), apierrors.IsServerTimeout(err),
		apierrors.IsTooManyRequests(err), apierrors.IsServiceUnavailable(err),
		utilnet.IsConnectionReset(err), utilnet.IsProbableEOF(err):
		return true
	default:
		return false
	}
}
