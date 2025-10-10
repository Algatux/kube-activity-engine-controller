package exceptions

type NoHandlerError struct {
	Resource any
	Err      error
}

func (e *NoHandlerError) Error() string {
	return "no handler found"
}

func (e *NoHandlerError) Unwrap() error {
	return e.Err
}
