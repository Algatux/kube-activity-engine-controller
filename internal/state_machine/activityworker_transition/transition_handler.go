package activityworker_transition

import (
	"context"

	"algatux.dev/kube-activity-engine/api/v1beta1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type ActivityWorkerStateTransitionHandler interface {
	Change(ctx context.Context, kubeClient client.Client, activityWorker *v1beta1.ActivityWorker) (reconcile.Result, error)
	CanChange(activityWorker *v1beta1.ActivityWorker) bool
	Name() string
}
