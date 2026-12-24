package virtualcluster_test

import (
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/capstan-operator/capstan/operatortest"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

var graceNow = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func failedK3k(age time.Duration, pods ...*corev1.Pod) []operatortest.ReconcileOption {
	cluster := factory.K3kCluster(factory.Named("tenants", "alice"), factory.InPhase("Failed"), factory.CreatedAt(graceNow.Add(-age)), reasoned("BootstrapTimeout"))
	opts := []operatortest.ReconcileOption{operatortest.WithNow(graceNow), operatortest.WithOwned(cluster)}
	for _, pod := range pods {
		opts = append(opts, operatortest.WithObjects(pod))
	}

	return opts
}

func serverPod(modify func(*corev1.Pod)) *corev1.Pod {
	pod := &corev1.Pod{
		Namespace: "tenants", Name: "k3k-alice-server-0", Labels: map[string]string{"cluster": "alice", "role": "server"},
	}
	modify(pod)

	return pod
}

func pulling(pod *corev1.Pod) {
	pod.Status.Phase = corev1.PodPending
	pod.Status.ContainerStatuses = []corev1.ContainerStatus{{State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ContainerCreating"}}}}
}

func backingOff(pod *corev1.Pod) {
	pod.Status.Phase = corev1.PodPending
	pod.Status.ContainerStatuses = []corev1.ContainerStatus{{State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ImagePullBackOff", Message: "back-off pulling image"}}}}
}

func runningFor(age time.Duration) func(*corev1.Pod) {
	return func(pod *corev1.Pod) {
		started := metav1.NewTime(graceNow.Add(-age))
		pod.Status.Phase = corev1.PodRunning
		pod.Status.StartTime = &started
		pod.Status.ContainerStatuses = []corev1.ContainerStatus{{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: started}}}}
	}
}

func assertStillStarting(t *testing.T, subject *v1.VirtualCluster, outcome *operatortest.Outcome, requeue time.Duration) {
	t.Helper()

	got := outcome.Result.Readiness()
	if got.Status != metav1.ConditionFalse || got.Reason != "AwaitingK3k" || !strings.Contains(got.Message, "k3k is still starting: k3k says BootstrapTimeout") {
		t.Errorf("Ready = %s/%s (%s), want False/AwaitingK3k saying k3k is still starting", got.Status, got.Reason, got.Message)
	}
	if subject.Status.Phase != v1.Provisioning {
		t.Errorf("phase = %q, want %q", subject.Status.Phase, v1.Provisioning)
	}
	if outcome.Result.Requeue() != requeue {
		t.Errorf("requeue = %s, want %s", outcome.Result.Requeue(), requeue)
	}
}

func assertFailed(t *testing.T, subject *v1.VirtualCluster, outcome *operatortest.Outcome, reason string) {
	t.Helper()

	got := outcome.Result.Readiness()
	if got.Status != metav1.ConditionFalse || got.Reason != reason {
		t.Errorf("Ready = %s/%s (%s), want False/%s", got.Status, got.Reason, got.Message, reason)
	}
	if subject.Status.Phase != v1.Failed {
		t.Errorf("phase = %q, want %q", subject.Status.Phase, v1.Failed)
	}
}

func TestAFailedK3kClusterWithNoServerPodYetIsStillProvisioningUntilTheLimit(t *testing.T) {
	subject := factory.VirtualCluster()

	outcome := reconcile(t, subject, failedK3k(time.Minute)...)

	assertStillStarting(t, subject, outcome, 14*time.Minute)
}

func TestAFailedK3kClusterWhoseServerPodIsStillPullingIsProvisioningAt12Minutes(t *testing.T) {
	subject := factory.VirtualCluster()

	outcome := reconcile(t, subject, failedK3k(12*time.Minute, serverPod(pulling))...)

	assertStillStarting(t, subject, outcome, 3*time.Minute)
}

func TestAFailedK3kClusterWhoseServerPodIsStillPullingIsFailedAt16Minutes(t *testing.T) {
	subject := factory.VirtualCluster()

	outcome := reconcile(t, subject, failedK3k(16*time.Minute, serverPod(pulling))...)

	assertFailed(t, subject, outcome, "BootstrapTimeout")
}

func TestAFailedK3kClusterWhoseServerPodIsInImagePullBackOffIsFailedAtOnceWithServerNotStarting(t *testing.T) {
	subject := factory.VirtualCluster()

	outcome := reconcile(t, subject, failedK3k(time.Minute, serverPod(backingOff))...)

	assertFailed(t, subject, outcome, "ServerNotStarting")
	if message := outcome.Result.Readiness().Message; message != "k3k-alice-server-0: ImagePullBackOff: back-off pulling image" {
		t.Errorf("message = %q, want the pod, the waiting reason and its message", message)
	}
}

func TestAFailedK3kClusterWhoseServerPodRanForHalfAMinuteIsStillProvisioning(t *testing.T) {
	subject := factory.VirtualCluster()

	outcome := reconcile(t, subject, failedK3k(20*time.Minute, serverPod(runningFor(30*time.Second)))...)

	assertStillStarting(t, subject, outcome, 90*time.Second)
}

func TestAFailedK3kClusterWhoseServerPodRanForThreeMinutesIsFailed(t *testing.T) {
	subject := factory.VirtualCluster()

	outcome := reconcile(t, subject, failedK3k(20*time.Minute, serverPod(runningFor(3*time.Minute)))...)

	assertFailed(t, subject, outcome, "BootstrapTimeout")
}

func TestAK3kClusterThatFailedThenBecameReadyIsReady(t *testing.T) {
	subject := factory.VirtualCluster()
	reconcile(t, subject, failedK3k(time.Minute)...)

	ready := factory.K3kCluster(factory.Named("tenants", "alice"), factory.InPhase("Ready"), factory.CreatedAt(graceNow.Add(-2*time.Minute)))
	outcome := reconcile(t, subject, operatortest.WithNow(graceNow), operatortest.WithOwned(ready))

	got := outcome.Result.Readiness()
	if got.Status != metav1.ConditionTrue || subject.Status.Phase != v1.Ready {
		t.Errorf("Ready = %s/%s, phase = %q, want True and %q", got.Status, got.Reason, subject.Status.Phase, v1.Ready)
	}
}
