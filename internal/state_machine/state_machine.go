package state_machine

import (
	"errors"

	"algatux.dev/kube-activity-engine/api/v1beta1"
	"algatux.dev/kube-activity-engine/internal/exceptions"
	"algatux.dev/kube-activity-engine/internal/state_machine/activity_transition"
	"algatux.dev/kube-activity-engine/internal/state_machine/activityworker_transition"
)

func RetrieveTransitionHandlerForActivity(activity *v1beta1.Activity) (activity_transition.ActivityStateTransitionHandler, error) {
	for _, h := range activityHandlers() {
		if h.CanChange(activity) {
			return h, nil
		}
	}

	return nil, &exceptions.NoHandlerError{Resource: *activity, Err: errors.New("no handler found")}
}

func activityHandlers() []activity_transition.ActivityStateTransitionHandler {
	return []activity_transition.ActivityStateTransitionHandler{
		&activity_transition.EmptyConditionsHandler{},
		&activity_transition.InitializationConditionsHandler{},
	}
}

func RetrieveTransitionHandlerForActivityWorker(activityWorker *v1beta1.ActivityWorker) (activityworker_transition.ActivityWorkerStateTransitionHandler, error) {
	for _, h := range activityWorkerHandlers() {
		if h.CanChange(activityWorker) {
			return h, nil
		}
	}

	return nil, &exceptions.NoHandlerError{Resource: *activityWorker, Err: errors.New("no handler found")}
}

func activityWorkerHandlers() []activityworker_transition.ActivityWorkerStateTransitionHandler {
	return []activityworker_transition.ActivityWorkerStateTransitionHandler{
		&activityworker_transition.EmptyConditionsHandler{},
		&activityworker_transition.InitializationConditionsHandler{},
	}
}
