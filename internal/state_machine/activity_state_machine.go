package state_machine

import (
	"errors"

	"algatux.dev/kube-activity-engine/api/v1beta1"
	"algatux.dev/kube-activity-engine/internal/exceptions"
	"algatux.dev/kube-activity-engine/internal/state_machine/transitions"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func RetrieveTransitionHandler(activity *v1beta1.Activity, kubeClient *client.Client) (transitions.ActivityStateTransitionHandler, error) {
	var handler transitions.ActivityStateTransitionHandler
	for _, h := range GetAllHandlers() {
		if h.CanChange(activity) {
			handler = h
			// If the handler is client-aware, set the client
			if clientAwareHandler, ok := handler.(*transitions.ClientAwareActivityStateTransitionHandler); ok {
				clientAwareHandler.SetClient(*kubeClient)
			}
			return handler, nil
		}
	}

	return nil, &exceptions.NoHandlerError{Resource: *activity, Err: errors.New("no handler found")}
}

func GetAllHandlers() []transitions.ActivityStateTransitionHandler {
	return []transitions.ActivityStateTransitionHandler{
		&transitions.EmptyConditionsHandler{},
		&transitions.InitializationConditionsHandler{},
	}
}
