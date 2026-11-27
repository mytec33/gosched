package workflow

import (
	"errors"
	"fmt"
	"strings"
)

const (
	MaxDisabledReasonLength int = 256
	MaxRetryCount           int = 8
	MaxRetryPauseLimit      int = 7200
	MaxStepsCount           int = 32
	MaxWorkflowNameLength   int = 256
)

var (
	ErrEnabledRequired          = errors.New("enabled is a required field having a value of true or false")
	ErrDisabledReasonRequired   = errors.New("disabled reason required when enabled equals false")
	ErrDisabledReasonNotAllowed = errors.New("disabled reason not allowed if enabled equals true")

	ErrFieldEmpty            = errors.New("cannot be empty")
	ErrFieldTooLong          = errors.New("too long")
	ErrFieldWhitespaceOnly   = errors.New("cannot be all whitespace")
	ErrFieldWhitespacePadded = errors.New("leading or trailing whitespace")

	ErrOnFailureInvalid  = errors.New("invalid workflow on failure mode")
	ErrOnFailureRequired = errors.New("onFailure field required")

	ErrRetryCountNegative = fmt.Errorf("retry count must be 0 to %d", MaxRetryCount)
	ErrRetryCountTooLarge = fmt.Errorf("retry count must be 0 to %d", MaxRetryCount)
	ErrRetryNotAllowed    = fmt.Errorf("retry not allowed with abort or continue")
	ErrRetryPauseNegative = fmt.Errorf("retry pause seconds must be 0 to %d", MaxRetryPauseLimit)
	ErrRetryPauseTooLarge = fmt.Errorf("retry pause seconds must be 0 to %d", MaxRetryPauseLimit)
	ErrRetryRequired      = errors.New("retry config required when onFailure is set to retry")

	ErrStepsCountExceeded = fmt.Errorf("too many steps in workflow: max is %d", MaxStepsCount)
	ErrStepsDuplicateName = errors.New("step name is a duplicate")
	ErrStepsRequired      = fmt.Errorf("steps are required")

	ErrTriggerRequired        = fmt.Errorf("trigger field is required")
	ErrTriggerBeginAtRequired = errors.New("trigger beginAt field is required")
	ErrTriggerEveryRequired   = errors.New("trigger every field is required")
)

type WorkflowRaw struct {
	Name           string       `json:"name"`
	Enabled        *bool        `json:"enabled"`
	DisabledReason *string      `json:"disabledReason"`
	Trigger        *TriggerRaw  `json:"trigger"`
	OnFailure      *string      `json:"onFailure"`
	Retry          *RetryPolicy `json:"retry"`
	Steps          []StepRaw    `json:"steps"`
}

func (raw WorkflowRaw) Validate(sourceFile string) (Workflow, []error) {
	var workflow Workflow
	var errorList []error

	workflow.SourceFile = sourceFile

	field := "workflow.name"
	errorList = append(errorList, validateWorkflowStringValue(field, raw.Name,
		MaxWorkflowNameLength)...)
	workflow.Name = raw.Name

	enabled, disabledReason, errList := validateEnabled(raw.Enabled, raw.DisabledReason)
	if len(errList) > 0 {
		errorList = append(errorList, errList...)
	} else {
		workflow.Enabled = enabled
		workflow.DisabledReason = disabledReason
	}

	trigger, errList := validateTrigger(raw.Trigger)
	if len(errList) > 0 {
		errorList = append(errorList, errList...)
	} else {
		workflow.Trigger = trigger
	}

	mode, retry, errList := validateOnFailure(raw.OnFailure, raw.Retry)
	if len(errList) > 0 {
		errorList = append(errorList, errList...)
	} else {
		workflow.OnFailure = mode

		if mode == Retry {
			workflow.Retry = retry
		}
	}

	if len(raw.Steps) == 0 {
		errorList = append(errorList, ErrStepsRequired)
	}

	if len(raw.Steps) > MaxStepsCount {
		errorList = append(errorList, ErrStepsCountExceeded)
	}

	for i := range raw.Steps {
		step, errs := raw.Steps[i].Validate()
		if len(errs) > 0 {
			errorList = append(errorList, errs...)
		} else {
			workflow.Steps = append(workflow.Steps, step)
		}
	}

	errorList = append(errorList, validateUniqueStepNames(workflow.Steps)...)

	if len(errorList) > 0 {
		return Workflow{}, errorList
	}

	return workflow, errorList
}

func validateEnabled(enabled *bool, disabledReason *string) (bool, string, []error) {
	if enabled == nil {
		return false, "", []error{ErrEnabledRequired}
	}

	if !*enabled {
		if disabledReason == nil {
			return false, "", []error{ErrDisabledReasonRequired}
		} else {
			field := "workflow.disabledReason"
			errs := validateWorkflowStringValue(field, *disabledReason, MaxDisabledReasonLength)
			if len(errs) > 0 {
				return false, "", errs
			}
			return *enabled, *disabledReason, nil
		}
	} else if *enabled && disabledReason != nil {
		return false, "", []error{ErrDisabledReasonNotAllowed}
	}

	// If enabled and no disabled reason
	return *enabled, "", nil
}

func validateOnFailure(onFailure *string, retryPolicy *RetryPolicy) (FailureMode, RetryPolicy, []error) {
	var errs []error

	if onFailure == nil {
		return "", RetryPolicy{}, []error{ErrOnFailureRequired}
	}

	switch strings.ToLower(*onFailure) {
	case "abort":
		if retryPolicy != nil {
			return "", RetryPolicy{}, []error{ErrRetryNotAllowed}
		}
		return Abort, RetryPolicy{}, nil
	case "continue":
		if retryPolicy != nil {
			return "", RetryPolicy{}, []error{ErrRetryNotAllowed}
		}
		return Continue, RetryPolicy{}, nil
	case "retry":
		if retryPolicy == nil {
			return "", RetryPolicy{}, []error{ErrRetryRequired}
		}

		if retryPolicy.NumberRetries < 0 {
			errs = append(errs, ErrRetryCountNegative)
		}

		if retryPolicy.NumberRetries > MaxRetryCount {
			errs = append(errs, ErrRetryCountTooLarge)
		}

		if retryPolicy.PauseSeconds < 0 {
			errs = append(errs, ErrRetryPauseNegative)
		}

		if retryPolicy.PauseSeconds > MaxRetryPauseLimit {
			errs = append(errs, ErrRetryPauseTooLarge)
		}

		if len(errs) > 0 {
			return "", RetryPolicy{}, errs
		}

		retry := RetryPolicy{NumberRetries: retryPolicy.NumberRetries, PauseSeconds: retryPolicy.PauseSeconds}
		return Retry, retry, nil
	default:
		return "", RetryPolicy{}, []error{fmt.Errorf("%w: %q", ErrOnFailureInvalid, *onFailure)}
	}
}

func validateTrigger(trigger *TriggerRaw) (Trigger, []error) {
	if trigger == nil {
		return Trigger{}, []error{ErrTriggerRequired}
	}

	var errs []error
	if trigger.BeginAt == nil {
		errs = append(errs, ErrTriggerBeginAtRequired)
	}

	if trigger.Every == nil {
		errs = append(errs, ErrTriggerEveryRequired)
	}

	if len(errs) > 0 {
		return Trigger{}, errs
	}

	return Trigger{BeginAt: *trigger.BeginAt, Every: *trigger.Every}, nil
}

func validateWorkflowStringValue(field string, s string, maxLength int) []error {
	var errorList []error
	trimmed := strings.TrimSpace(s)

	if s == "" {
		errorList = append(errorList, fmt.Errorf("%s: %w", field, ErrFieldEmpty))
	} else if trimmed == "" {
		errorList = append(errorList, fmt.Errorf("%s: %w", field, ErrFieldWhitespaceOnly))
	} else if trimmed != s {
		errorList = append(errorList, fmt.Errorf("%s: %w", field, ErrFieldWhitespacePadded))
	} else if len(trimmed) > maxLength {
		errorList = append(errorList, fmt.Errorf("%s: %w", field, ErrFieldTooLong))
	}

	return errorList
}

func validateUniqueStepNames(steps []Step) []error {
	stepNames := make(map[string]struct{})
	var errors []error

	for _, step := range steps {
		_, exists := stepNames[step.Name]
		if exists {
			errors = append(errors, fmt.Errorf("%w: %s", ErrStepsDuplicateName, step.Name))
		} else {
			stepNames[step.Name] = struct{}{}
		}
	}

	return errors
}
