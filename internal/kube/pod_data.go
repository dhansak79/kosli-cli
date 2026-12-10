package kube

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/kosli-dev/cli/internal/logger"
	"golang.org/x/sync/errgroup"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// K8sEnvRequest represents the PUT request body to be sent to kosli from k8s
type K8sEnvRequest struct {
	Artifacts []*PodData `json:"artifacts"`
}

// PodData represents the harvested pod data
type PodData struct {
	PodName           string                  `json:"podName"`
	Namespace         string                  `json:"namespace"`
	Digests           map[string]string       `json:"digests"`
	CreationTimestamp int64                   `json:"creationTimestamp"`
	Owners            []metav1.OwnerReference `json:"owners"`
}

// NewPodData creates a PodData object from a k8s pod
func NewPodData(pod *corev1.Pod, logger *logger.Logger) (*PodData, error) {
	creationTimestamp := pod.GetObjectMeta().GetCreationTimestamp()
	owners := pod.GetObjectMeta().GetOwnerReferences()
	digests, unusable := podDigests(pod)
	// an empty image ID is transient (image still pulling, kubelet status not yet
	// populated) and a malformed one is the runtime's doing; neither is a reason to
	// fail the snapshot. A pod with nothing to report is skipped rather than sent as
	// an artifact with no digests.
	if len(digests) == 0 {
		reason := ""
		if len(unusable) > 0 {
			reason = ": " + strings.Join(unusable, ", ")
		}
		logger.Warn("skipping %s pod %s in namespace %s as none of its containers has a usable image ID%s", pod.Status.Phase, pod.Name, pod.Namespace, reason)
		return nil, nil
	}
	if len(unusable) > 0 {
		logger.Warn("%s pod %s in namespace %s has containers without a usable image ID, reporting it without them: %s", pod.Status.Phase, pod.Name, pod.Namespace, strings.Join(unusable, ", "))
	}

	return &PodData{
		PodName:           pod.Name,
		Namespace:         pod.Namespace,
		Digests:           digests,
		CreationTimestamp: creationTimestamp.Unix(),
		Owners:            owners,
	}, nil
}

func podDigests(pod *corev1.Pod) (map[string]string, []string) {
	digests := make(map[string]string)

	unusable := []string{}
	for _, cs := range pod.Status.ContainerStatuses {
		fingerprint, err := imageFingerprint(cs.ImageID)
		if err != nil {
			unusable = append(unusable, fmt.Sprintf("%s (%v)", cs.Name, err))
			continue
		}
		digests[artifactName(pod, cs)] = fingerprint
	}
	return digests, unusable
}

// ProcessPods returns the PodData of the Running and Failed pods among pods.
func ProcessPods(pods []corev1.Pod, logger *logger.Logger) ([]*PodData, error) {
	podsData := []*PodData{}
	var mutex sync.Mutex
	group, ctx := errgroup.WithContext(context.Background())
	for _, pod := range pods {
		if pod.Status.Phase != corev1.PodRunning && pod.Status.Phase != corev1.PodFailed {
			continue
		}
		group.Go(func() error {
			if ctx.Err() != nil {
				return nil
			}
			data, err := NewPodData(&pod, logger)
			// NewPodData returns nil when there are no usable image IDs.
			if err != nil || data == nil {
				return err
			}
			mutex.Lock()
			podsData = append(podsData, data)
			mutex.Unlock()
			return nil
		})
	}
	err := group.Wait()
	return podsData, err
}
