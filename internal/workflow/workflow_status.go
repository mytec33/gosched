package workflow

type WorkflowStatus string

const (
	StatusCompleted WorkflowStatus = "completed"
	StatusPartial   WorkflowStatus = "partial"
	StatusFailed    WorkflowStatus = "failed"
	StatusSkipped   WorkflowStatus = "skipped"
	StatusUnknown   WorkflowStatus = "unknown"
)
