package exceptions

import "algatux.dev/kube-activity-engine/api/v1beta1"

type NoHandlerError struct {
	Resource v1beta1.Activity
	Err      error
}

func (e *NoHandlerError) Error() string {
	return "no handler found"
}

func (e *NoHandlerError) Unwrap() error {
	return e.Err
}
