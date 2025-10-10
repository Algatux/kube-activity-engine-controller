package activityworker_transition

import (
	"context"

	"algatux.dev/kube-activity-engine/api/v1beta1"
	"algatux.dev/kube-activity-engine/api/v1beta1/states"
	"k8s.io/apimachinery/pkg/api/meta"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// EmptyConditionsHandler is a sample implementation of ActivityStateTransitionHandler
// that handles activities with empty conditions.
type EmptyConditionsHandler struct{}

func (h *EmptyConditionsHandler) Change(_ context.Context, _ client.Client, activityWorker *v1beta1.ActivityWorker) (reconcile.Result, error) {
	meta.SetStatusCondition(
		&activityWorker.Status.Conditions,
		v1.Condition{
			Type:               states.Initialization.String(),
			Status:             v1.ConditionTrue,
			LastTransitionTime: v1.Now(),
			Reason:             "uninitialized_activityworker",
			Message:            "The ActivityWorker needs to be initialized",
		},
	)

	return reconcile.Result{}, nil
}

func (h *EmptyConditionsHandler) Name() string {
	return "EmptyConditionsHandler"
}

func (h *EmptyConditionsHandler) CanChange(activityWorker *v1beta1.ActivityWorker) bool {
	return len(activityWorker.Status.Conditions) == 0
}
