package kube

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// containerStatus is the (image, imageID) pair kubelet reports per container. An empty
// imageID models a container the kubelet has not reported an image for yet.
type containerStatus struct{ image, imageID string }

// podWithStatuses builds a pod in the given phase with one container status per
// containerStatus, in order.
func podWithStatuses(name string, phase corev1.PodPhase, statuses ...containerStatus) corev1.Pod {
	containerStatuses := make([]corev1.ContainerStatus, 0, len(statuses))
	for i, s := range statuses {
		containerStatuses = append(containerStatuses, corev1.ContainerStatus{
			Name:    fmt.Sprintf("container-%d", i),
			Image:   s.image,
			ImageID: s.imageID,
		})
	}
	return corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "test-ns"},
		Status:     corev1.PodStatus{Phase: phase, ContainerStatuses: containerStatuses},
	}
}

// podWithSpec builds a Running pod whose containers have a spec image as well as a
// status, which is what a digest-pinned pod looks like. specImages are matched to
// statuses by position, as container-N.
func podWithSpec(name string, specImages []string, statuses ...containerStatus) corev1.Pod {
	pod := podWithStatuses(name, corev1.PodRunning, statuses...)
	containers := make([]corev1.Container, 0, len(specImages))
	for i, image := range specImages {
		containers = append(containers, corev1.Container{
			Name:  fmt.Sprintf("container-%d", i),
			Image: image,
		})
	}
	pod.Spec = corev1.PodSpec{Containers: containers}
	return pod
}

const (
	nginxImageID   = "docker-pullable://nginx@sha256:644a70516a26004c97d0d85c7fe1d0c3a67ea8ab7ddf4aff193d9f301670cf36"
	busyboxImageID = "docker-pullable://busybox@sha256:123a70516a26004c97d0d85c7fe1d0c3a67ea8ab7ddf4aff193d9f301670cf36"
)
