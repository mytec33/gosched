package workflow

type FailureMode string

const (
	Abort    FailureMode = "abort"
	Continue FailureMode = "continue"
	Retry    FailureMode = "retry"
)
