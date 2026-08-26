package workflow

import "captcha/internal/runtimeflow"

type SuccessAudit interface {
	Published(string)
}

func ApplyVerification(target string, tx runtimeflow.VerificationTransaction, audit SuccessAudit, operation func() error) error {
	if err := tx.Finish(operation()); err != nil {
		return err
	}
	audit.Published(target)
	return nil
}
