package runtimeflow

import "errors"

type VerificationTransaction struct {
	Commit   func() error
	Rollback func() error
}

func (t VerificationTransaction) Finish(operationErr error) error {
	if operationErr != nil {
		if t.Rollback == nil {
			return operationErr
		}
		return errors.Join(operationErr, t.Rollback())
	}
	if t.Commit == nil {
		return nil
	}
	return t.Commit()
}
