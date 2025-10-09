package state_machine

import (
	"errors"

	"algatux.dev/kube-activity-engine/api/v1beta1"
	"algatux.dev/kube-activity-engine/internal/exceptions"
	"algatux.dev/kube-activity-engine/internal/state_machine/transitions"
)

func RetrieveTransitionHandler(activity *v1beta1.Activity) (transitions.ActivityStateTransitionHandler, error) {
	for _, h := range GetAllHandlers() {
		if h.CanChange(activity) {
			return h, nil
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
