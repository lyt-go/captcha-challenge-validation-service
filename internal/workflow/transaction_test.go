package workflow

import (
	"errors"
	"testing"

	"captcha/internal/runtimeflow"
)

type auditSink struct{ targets []string }

func (a *auditSink) Published(target string) { a.targets = append(a.targets, target) }

func TestFailedCommitDoesNotPublishSuccess(t *testing.T) {
	rejected := errors.New("verification rejected")
	rollbackFailed := errors.New("rollback failed")
	audit := &auditSink{}
	tx := runtimeflow.VerificationTransaction{
		Rollback: func() error { return rollbackFailed },
	}
	err := ApplyVerification("user@example.com", tx, audit, func() error { return rejected })
	if !errors.Is(err, rejected) || !errors.Is(err, rollbackFailed) {
		t.Fatalf("failed verification lost operation or rollback error: %v", err)
	}
	if len(audit.targets) != 0 {
		t.Fatalf("failed verification published a success audit: %#v", audit.targets)
	}
}
