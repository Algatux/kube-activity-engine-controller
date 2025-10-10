package activityworker_transition

import (
	"context"

	"algatux.dev/kube-activity-engine/api/v1beta1"
	"algatux.dev/kube-activity-engine/api/v1beta1/states"
	"github.com/google/uuid"
	v1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// InitializationConditionsHandler is a sample implementation of ActivityStateTransitionHandler
// that handles activities in the Initialization state.
type InitializationConditionsHandler struct{}

func (h *InitializationConditionsHandler) Change(ctx context.Context, c client.Client, activityWorker *v1beta1.ActivityWorker) (reconcile.Result, error) {

	activityWorker.Labels["kube-activity-engine.algatux.dev/activity-worker"] = activityWorker.Name

	job := v1.Job{}
	job.SetNamespace(activityWorker.Namespace)
	job.SetName(uuid.New().String())
	job.SetLabels(activityWorker.Labels)
	job.Spec.Template.Spec.RestartPolicy = corev1.RestartPolicyNever
	job.Spec.Template.Spec.Containers = []corev1.Container{
		{
			Name:            activityWorker.Spec.Job.Name,
			Image:           activityWorker.Spec.Job.Image,
			Command:         activityWorker.Spec.Job.Command,
			Args:            activityWorker.Spec.Job.Args,
			Env:             activityWorker.Spec.Job.Env,
			ImagePullPolicy: activityWorker.Spec.Job.ImagePullPolicy,
		},
	}

	err := c.Create(ctx, &job)
	if err != nil {
		return reconcile.Result{}, err
	}

	meta.SetStatusCondition(
		&activityWorker.Status.Conditions,
		metav1.Condition{
			Type:               states.Progressing.String(),
			Status:             metav1.ConditionTrue,
			LastTransitionTime: metav1.Now(),
			Reason:             "initialized_activityworker",
			Message:            "The ActivityWorker has been initialized",
		},
	)

	return reconcile.Result{}, nil
}

func (h *InitializationConditionsHandler) Name() string {
	return "InitializationConditionsHandler"
}

func (h *InitializationConditionsHandler) CanChange(activityWorker *v1beta1.ActivityWorker) bool {
	if len(activityWorker.Status.Conditions) == 0 {
		return false
	}
	lastCondition := activityWorker.Status.Conditions[len(activityWorker.Status.Conditions)-1]

	return lastCondition.Type == "Initialization" && lastCondition.Status == "True"
}
