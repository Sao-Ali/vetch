package cluster

import (
	"strconv"

	v1alpha1 "github.com/Sao-Ali/vetch/api/v1alpha1"
	"k8s.io/apimachinery/pkg/api/meta"
)

func model(vic *v1alpha1.VirtualInferenceCluster) string {
	if vic.Spec.Model == nil {
		return "-"
	}
	return *vic.Spec.Model
}

func vmCount(vic *v1alpha1.VirtualInferenceCluster) string {
	if vic.Spec.VMCount == nil {
		return "-"
	}
	return strconv.FormatInt(int64(*vic.Spec.VMCount), 10)
}

func available(vic *v1alpha1.VirtualInferenceCluster) string {
	condition := meta.FindStatusCondition(vic.Status.Conditions, "Available")
	if condition == nil {
		return "Unknown"
	}
	return string(condition.Status)
}
