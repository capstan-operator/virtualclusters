package virtualcluster

import (
	"fmt"
	"slices"
	"time"

	corev1 "k8s.io/api/core/v1"

	"github.com/capstan-operator/capstan"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

const (
	pullingLimit   = 15 * time.Minute
	runningSettle  = 2 * time.Minute
	serverRoleName = "server"
)

var brokenWaitingReasons = []string{"ErrImagePull", "ImagePullBackOff", "InvalidImageName", "CreateContainerConfigError", "CrashLoopBackOff"}

func serverPods(r *operator.Request, virtualCluster *v1.VirtualCluster) ([]*corev1.Pod, error) {
	return r.List[corev1.Pod](map[string]string{"cluster": virtualCluster.Name, "role": serverRoleName})
}

func brokenServer(pods []*corev1.Pod) string {
	for _, pod := range pods {
		statuses := slices.Concat(pod.Status.InitContainerStatuses, pod.Status.ContainerStatuses)
		for _, status := range statuses {
			if waiting := status.State.Waiting; waiting != nil && slices.Contains(brokenWaitingReasons, waiting.Reason) {
				return fmt.Sprintf("%s: %s: %s", pod.Name, waiting.Reason, waiting.Message)
			}
		}
	}

	return ""
}

func startingFor(pods []*corev1.Pod, created, now time.Time) time.Duration {
	if !allRunning(pods) {
		return created.Add(pullingLimit).Sub(now)
	}

	return latestStart(pods).Add(runningSettle).Sub(now)
}

func allRunning(pods []*corev1.Pod) bool {
	if len(pods) == 0 {
		return false
	}

	return !slices.ContainsFunc(pods, func(pod *corev1.Pod) bool { return pod.Status.Phase != corev1.PodRunning })
}

func latestStart(pods []*corev1.Pod) time.Time {
	var latest time.Time
	for _, pod := range pods {
		if pod.Status.StartTime != nil && pod.Status.StartTime.After(latest) {
			latest = pod.Status.StartTime.Time
		}
		for _, status := range pod.Status.ContainerStatuses {
			if running := status.State.Running; running != nil && running.StartedAt.After(latest) {
				latest = running.StartedAt.Time
			}
		}
	}

	return latest
}
