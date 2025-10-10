package activity_transition

import (
	"context"

	"algatux.dev/kube-activity-engine/api/v1beta1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type ActivityStateTransitionHandler interface {
	Change(ctx context.Context, kubeClient client.Client, activity *v1beta1.Activity) (reconcile.Result, error)
	CanChange(activity *v1beta1.Activity) bool
	Name() string
}
