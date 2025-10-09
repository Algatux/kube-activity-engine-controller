package transitions

import (
	"context"

	"algatux.dev/kube-activity-engine/api/v1beta1"
	"github.com/google/uuid"
	v2 "k8s.io/api/core/v1"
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
	//backoffLimit := int32(1)
	//&v1.Job{
	//	Spec: v1.JobSpec{
	//		BackoffLimit: &backoffLimit,
	//		Template: v2.PodTemplateSpec{
	//			ObjectMeta: metav1.ObjectMeta{},
	//			Spec: v2.PodSpec{
	//				Containers: []v2.Container{
	//					{
	//						Name:    uuid.New().String(),
	//						Image:   "bash:5.0",
	//						Command: []string{"bash", "-c"},
	//						Args:    []string{"echo done!"},
	//						Env: []v2.EnvVar{
	//							{Name: "TEST", Value: "FAKE"},
	//						},
	//						ImagePullPolicy: "IfNotPresent",
	//					},
	//				},
	//			},
	//		},
	//	},
	//}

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
