package workflow

import "captcha/internal/runtimeflow"

type SuccessAudit interface {
	Published(string)
}

// ApplyVerification 执行验证操作并按结果提交或回滚事务。
//
// 仅当操作成功且提交事务成功后，才发布成功审计。
// 操作失败时执行回滚（错误信息由事务合并保留），不发布成功审计。
func ApplyVerification(target string, tx runtimeflow.VerificationTransaction, audit SuccessAudit, operation func() error) error {
	operationErr := operation()
	if finishErr := tx.Finish(operationErr); finishErr != nil {
		return finishErr
	}
	if operationErr == nil {
		audit.Published(target)
	}
	return nil
}
