package transitions

import (
	"algatux.dev/kube-activity-engine/api/v1beta1"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// InitializationConditionsHandler is a sample implementation of ActivityStateTransitionHandler
// that handles activities in the Initialization state.
type InitializationConditionsHandler struct {
	ch ClientAwareActivityStateTransitionHandler
}

func (h *InitializationConditionsHandler) Change(activity *v1beta1.Activity) (reconcile.Result, error) {
	return reconcile.Result{}, nil
}

func (h *InitializationConditionsHandler) Name() string {
	return "InitializationConditionsHandler"
}

func (h *InitializationConditionsHandler) CanChange(activity *v1beta1.Activity) bool {
	if len(activity.Status.Conditions) == 0 {
		return false
	}
	lastCondition := activity.Status.Conditions[len(activity.Status.Conditions)-1]

	return lastCondition.Type == "Initialization" && lastCondition.Status == "True"
}
