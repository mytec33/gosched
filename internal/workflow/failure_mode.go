package workflow

import (
	"encoding/json"
	"errors"
	"fmt"
)

type FailureMode string

const (
	Abort    FailureMode = "abort"
	Continue FailureMode = "continue"
	Retry    FailureMode = "retry"
)

var (
	ErrOnFailureInvalid = errors.New("invalid workflow on failure mode")
)

func (f *FailureMode) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	switch s {
	case "abort":
		*f = Abort
	case "continue":
		*f = Continue
	case "retry":
		*f = Retry
	default:
		return fmt.Errorf("%w: %q", ErrOnFailureInvalid, s)
	}

	return nil
}
