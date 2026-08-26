package runtimeflow

import "errors"

type VerificationTransaction struct {
	Commit   func() error
	Rollback func() error
}

// Finish 根据操作结果提交或回滚事务。
//
// 操作失败时执行回滚：回滚成功则返回操作错误（保留最初的拒绝原因），
// 回滚也失败则把操作错误与回滚错误一并返回，两段错误都不丢弃。
// 绝不因回滚而吞掉操作错误。
func (t VerificationTransaction) Finish(operationErr error) error {
	if operationErr != nil {
		if t.Rollback == nil {
			return operationErr
		}
		if rollbackErr := t.Rollback(); rollbackErr != nil {
			return errors.Join(operationErr, rollbackErr)
		}
		return operationErr
	}
	if t.Commit == nil {
		return nil
	}
	return t.Commit()
}
