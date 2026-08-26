package workflow

import "captcha/internal/runtimeflow"

type VerificationBackend interface {
	Verify(string) error
}

type VerificationAudit interface {
	Record(string)
}

func VerifyWithRetry(target string, attempts int, backend VerificationBackend, audit VerificationAudit) error {
	if attempts < 1 {
		attempts = 1
	}
	for attempt := 0; attempt < attempts; attempt++ {
		err := runtimeflow.NormalizeVerificationError(backend.Verify(target))
		audit.Record(target)
		if err == nil {
			return nil
		}
		if attempt == attempts-1 {
			return err
		}
	}
	return nil
}
