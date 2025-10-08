package transitions

import (
	"fmt"

	"algatux.dev/kube-activity-engine/api/v1beta1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type ActivityStateTransitionHandler interface {
	Change(activity *v1beta1.Activity) (reconcile.Result, error)
	CanChange(activity *v1beta1.Activity) bool
	Name() string
}

type ClientAwareActivityStateTransitionHandler struct {
	client client.Client
}

func (c *ClientAwareActivityStateTransitionHandler) SetClient(client client.Client) {
	c.client = client
}

func (c *ClientAwareActivityStateTransitionHandler) GetClient() client.Client {
	return c.client
}

func (c *ClientAwareActivityStateTransitionHandler) Name() string {
	panic(fmt.Errorf("Name method not implemented"))
}

func (c *ClientAwareActivityStateTransitionHandler) CanChange(activity *v1beta1.Activity) bool {
	panic(fmt.Errorf("CanChange method not implemented"))
}

func (c *ClientAwareActivityStateTransitionHandler) Change(activity *v1beta1.Activity) (reconcile.Result, error) {
	panic(fmt.Errorf("Change method not implemented"))
}
