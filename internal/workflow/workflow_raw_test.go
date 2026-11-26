package workflow

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func assertHasValidationError(t *testing.T, validationErrors []error, want error) {
	t.Helper()

	for _, err := range validationErrors {
		if errors.Is(err, want) {
			return
		}
	}

	t.Fatalf("missing expected error %v in %v", want, validationErrors)
}

func validWorkflowRaw() WorkflowRaw {
	onFailure := string(Continue)
	enabled := true
	every, _ := ParseCadence("1d")
	beginAt, _ := ParseMinuteOfDay("10:35")

	return WorkflowRaw{
		Name:    "Workflow",
		Enabled: &enabled,
		Trigger: &TriggerRaw{
			Every:   &every,
			BeginAt: &beginAt,
		},
		Retry: &RetryPolicy{
			NumberRetries: 0,
			PauseSeconds:  0,
		},
		OnFailure: &onFailure,
		Steps: []StepRaw{
			{Name: "Step", Program: "program", Args: []string{"arg"}},
		},
	}
}

func TestWorkflowValidate(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(*WorkflowRaw)
		wantError error
		wantValue FailureMode
	}{
		{
			name: "onFailure abort",
			mutate: func(raw *WorkflowRaw) {
				onFailure := "abort"
				raw.OnFailure = &onFailure
				raw.Retry = &RetryPolicy{NumberRetries: 1, PauseSeconds: 1}
			},
			wantError: nil,
			wantValue: Abort,
		},
		{
			name: "onFailure ABORT",
			mutate: func(raw *WorkflowRaw) {
				onFailure := "ABORT"
				raw.OnFailure = &onFailure
				raw.Retry = &RetryPolicy{NumberRetries: 1, PauseSeconds: 1}
			},
			wantError: nil,
			wantValue: Abort,
		},
		{
			name: "onFailure continue",
			mutate: func(raw *WorkflowRaw) {
				onFailure := "continue"
				raw.OnFailure = &onFailure
				raw.Retry = &RetryPolicy{NumberRetries: 1, PauseSeconds: 1}
			},
			wantError: nil,
			wantValue: Continue,
		},
		{
			name: "onFailure CONTINUE",
			mutate: func(raw *WorkflowRaw) {
				onFailure := "CONTINUE"
				raw.OnFailure = &onFailure
				raw.Retry = &RetryPolicy{NumberRetries: 1, PauseSeconds: 1}
			},
			wantError: nil,
			wantValue: Continue,
		},
		{
			name: "onFailure retry",
			mutate: func(raw *WorkflowRaw) {
				onFailure := "retry"
				raw.OnFailure = &onFailure
				raw.Retry = &RetryPolicy{NumberRetries: 1, PauseSeconds: 1}
			},
			wantError: nil,
			wantValue: Retry,
		},
		{
			name: "onFailure RETRY",
			mutate: func(raw *WorkflowRaw) {
				onFailure := "RETRY"
				raw.OnFailure = &onFailure
				raw.Retry = &RetryPolicy{NumberRetries: 1, PauseSeconds: 1}
			},
			wantError: nil,
			wantValue: Retry,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wf := validWorkflowRaw()
			tt.mutate(&wf)

			sourceFileName := "not used - test source not file"
			got, validationErrors := wf.Validate(sourceFileName)

			numErrors := len(validationErrors)
			if numErrors > 0 {
				t.Fatalf("got %d errors, expected none: %s", numErrors, validationErrors)
			}

			if got.OnFailure != tt.wantValue {
				t.Fatalf("got %s, expected %s", got.OnFailure, tt.wantValue)
			}
		})
	}
}

func TestWorkflowValidate_Invalid(t *testing.T) {
	// only select whitespace tests are included as the validateWorkflowStringValue function
	// is tested heavily on its own. Leave a few here to prove higher level wiring works.
	tests := []struct {
		name      string
		mutate    func(*WorkflowRaw)
		wantError error
	}{
		{
			name: "workflow name empty",
			mutate: func(raw *WorkflowRaw) {
				raw.Name = ""
			},
			wantError: ErrFieldEmpty,
		},
		{
			name: "workflow invalid step rejected",
			mutate: func(raw *WorkflowRaw) {
				raw.Steps[0].Name = ""
			},
			wantError: ErrStepFieldEmpty,
		},
		{
			name: "workflow steps missing",
			mutate: func(raw *WorkflowRaw) {
				raw.Steps = nil
			},
			wantError: ErrStepsRequired,
		},
		{
			name: "workflow too many steps",
			mutate: func(raw *WorkflowRaw) {
				raw.Steps = repeatedSteps(MaxStepsCount + 1)
			},
			wantError: ErrStepsCountExceeded,
		},
		{
			name: "step name duplicate",
			mutate: func(raw *WorkflowRaw) {
				raw.Steps = append(raw.Steps, StepRaw{Name: "Step", Program: "program"})
			},
			wantError: ErrStepsDuplicateName,
		},
		{
			name: "enabled missing",
			mutate: func(raw *WorkflowRaw) {
				raw.Enabled = nil
			},
			wantError: ErrEnabledRequired,
		},
		{
			name: "disabled without reason",
			mutate: func(raw *WorkflowRaw) {
				enabled := false
				raw.Enabled = &enabled
			},
			wantError: ErrDisabledReasonRequired,
		},
		{
			name: "disabled reason on enabled workflow",
			mutate: func(raw *WorkflowRaw) {
				reason := "should not be allowed"
				raw.DisabledReason = &reason
			},
			wantError: ErrDisabledReasonNotAllowed,
		},
		{
			name: "disabled reason whitespace only",
			mutate: func(raw *WorkflowRaw) {
				enabled := false
				reason := "\t\n "
				raw.Enabled = &enabled
				raw.DisabledReason = &reason
			},
			wantError: ErrFieldWhitespaceOnly,
		},
		{
			name: "onFailure empty",
			mutate: func(raw *WorkflowRaw) {
				onFailure := ""
				raw.OnFailure = &onFailure
				raw.Retry = nil
			},
			wantError: ErrOnFailureInvalid,
		},
		{
			name: "onFailure invalid",
			mutate: func(raw *WorkflowRaw) {
				onFailure := "stop"
				raw.OnFailure = &onFailure
				raw.Retry = nil
			},
			wantError: ErrOnFailureInvalid,
		},
		{
			name: "onFailure invalid - number",
			mutate: func(raw *WorkflowRaw) {
				onFailure := "123"
				raw.OnFailure = &onFailure
				raw.Retry = nil
			},
			wantError: ErrOnFailureInvalid,
		},
		{
			name: "onFailure missing",
			mutate: func(raw *WorkflowRaw) {
				raw.OnFailure = nil
			},
			wantError: ErrOnFailureRequired,
		},
		{
			name: "retry policy requires retry config",
			mutate: func(raw *WorkflowRaw) {
				onFailure := string(Retry)
				raw.OnFailure = &onFailure
				raw.Retry = nil
			},
			wantError: ErrRetryRequired,
		},
		{
			name: "workflow retry number retries negative",
			mutate: func(raw *WorkflowRaw) {
				raw.Retry.NumberRetries = -1
			},
			wantError: ErrRetryCountNegative,
		},
		{
			name: "workflow retry number retries too large",
			mutate: func(raw *WorkflowRaw) {
				raw.Retry.NumberRetries = MaxRetryCount + 1
			},
			wantError: ErrRetryCountTooLarge,
		},
		{
			name: "workflow retry pause seconds negative",
			mutate: func(raw *WorkflowRaw) {
				raw.Retry.PauseSeconds = -1
			},
			wantError: ErrRetryPauseNegative,
		},
		{
			name: "workflow retry pause seconds too large",
			mutate: func(raw *WorkflowRaw) {
				raw.Retry.PauseSeconds = MaxRetryPauseLimit + 1
			},
			wantError: ErrRetryPauseTooLarge,
		},
		{
			name: "trigger block missing",
			mutate: func(raw *WorkflowRaw) {
				raw.Trigger = nil
			},
			wantError: ErrTriggerRequired,
		},
		{
			name: "trigger every missing",
			mutate: func(raw *WorkflowRaw) {
				raw.Trigger.Every = nil
			},
			wantError: ErrTriggerEveryRequired,
		},
		{
			name: "trigger beginAt missing",
			mutate: func(raw *WorkflowRaw) {
				raw.Trigger.BeginAt = nil
			},
			wantError: ErrTriggerBeginAtRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wf := validWorkflowRaw()
			tt.mutate(&wf)

			sourceFileName := "not used"
			got, validationErrors := wf.Validate(sourceFileName)

			assertHasValidationError(t, validationErrors, tt.wantError)

			if !reflect.DeepEqual(got, Workflow{}) {
				t.Fatalf("got %v, expected no trusted workflow", got)
			}
		})
	}
}

func TestWorkflowValidate_DisabledValid(t *testing.T) {
	wf := validWorkflowRaw()
	enabled := false
	reason := "maintenance window"
	wf.Enabled = &enabled
	wf.DisabledReason = &reason

	sourceFile := "not used"
	trusted, validationErrors := wf.Validate(sourceFile)
	if len(validationErrors) != 0 {
		t.Fatalf("expected no validation errors, got %v", validationErrors)
	}

	if trusted.Enabled {
		t.Fatal("expected trusted workflow to be disabled")
	}

	if trusted.DisabledReason != reason {
		t.Fatalf("DisabledReason = %q, want %q", trusted.DisabledReason, reason)
	}
}

func TestValidateWorkflowStringValue(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		maxLength int
		wantError error
	}{
		{"valid", "workflow", 20, nil},
		{"empty", "", 20, ErrFieldEmpty},
		{"whitespace only", "\t\n ", 20, ErrFieldWhitespaceOnly},
		{"leading whitespace", " workflow", 20, ErrFieldWhitespacePadded},
		{"trailing whitespace", "workflow ", 20, ErrFieldWhitespacePadded},
		{"too long", "workflow", 3, ErrFieldTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := validateWorkflowStringValue("field", tt.value, tt.maxLength)

			if tt.wantError == nil {
				if len(errs) != 0 {
					t.Fatalf("validateWorkflowStringValue() errors = %v, want none", errs)
				}
				return
			}

			assertHasValidationError(t, errs, tt.wantError)
		})
	}
}

func repeatedSteps(count int) []StepRaw {
	steps := make([]StepRaw, count)
	for i := range steps {
		steps[i] = StepRaw{Name: fmt.Sprintf("Step %d", i+1), Program: "program"}
	}

	return steps
}
