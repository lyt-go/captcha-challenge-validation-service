package runtimeflow

import (
	"errors"
	"fmt"
)

type TransientError struct{ Message string }

func (e *TransientError) Error() string { return e.Message }

type RejectedError struct{ Message string }

func (e *RejectedError) Error() string { return e.Message }

func NormalizeVerificationError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("verification backend: %w", err)
}

func IsTransient(err error) bool {
	var target *TransientError
	return errors.As(err, &target)
}
