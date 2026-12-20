package virtualcluster

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

func reasonOf(condition *metav1.Condition, fallback string) string {
	if condition == nil || condition.Reason == "" {
		return fallback
	}

	return condition.Reason
}

func messageOf(condition *metav1.Condition, fallback string) string {
	if condition == nil || condition.Message == "" {
		return fallback
	}

	return condition.Message
}
