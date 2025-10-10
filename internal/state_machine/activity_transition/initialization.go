package activity_transition

import (
	"context"
	"time"

	"algatux.dev/kube-activity-engine/api/v1beta1"
	"algatux.dev/kube-activity-engine/api/v1beta1/states"
	"github.com/google/uuid"
	v2 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// InitializationConditionsHandler is a sample implementation of ActivityStateTransitionHandler
// that handles activities in the Initialization state.
type InitializationConditionsHandler struct{}

func (h *InitializationConditionsHandler) Change(ctx context.Context, c client.Client, activity *v1beta1.Activity) (reconcile.Result, error) {

	worker := v1beta1.ActivityWorker{}
	worker.Name = uuid.New().String()
	worker.Namespace = activity.Namespace
	worker.SetLabels(map[string]string{
		"kube-activity-engine.algatux.dev/activity": activity.Name,
	})

	worker.Spec.Job = &v1beta1.ActivityJob{
		Name:            uuid.New().String(),
		Image:           "bash:5.0",
		Command:         []string{"bash", "-c"},
		Args:            []string{"echo done!"},
		Env:             []v2.EnvVar{{Name: "TEST", Value: "FAKE"}},
		ImagePullPolicy: "IfNotPresent",
	}

	err := c.Create(ctx, &worker)
	if err != nil {
		return reconcile.Result{}, err
	}

	meta.SetStatusCondition(
		&activity.Status.Conditions,
		v1.Condition{
			Type:               states.Progressing.String(),
			Status:             v1.ConditionTrue,
			LastTransitionTime: v1.Now(),
			Reason:             "initialized_activity",
			Message:            "The Activity has been initialized",
		},
	)

	activity.Status.WorkersStatus = []v1beta1.ActivityWorkerRefs{
		{
			Id:     worker.Name,
			Status: states.READY,
		},
	}

	return reconcile.Result{RequeueAfter: 5 * time.Second}, nil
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
