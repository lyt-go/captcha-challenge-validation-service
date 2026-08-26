// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"captcha/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateCaptcha(x *model.Captcha) error
	GetCaptcha(id string) (*model.Captcha, error)
	ListCaptchas() []*model.Captcha
	UpdateCaptcha(x *model.Captcha) error
	DeleteCaptcha(id string) error
	CreateScene(x *model.Scene) error
	GetScene(id string) (*model.Scene, error)
	ListScenes() []*model.Scene
	UpdateScene(x *model.Scene) error
	DeleteScene(id string) error
	CreateVerifyLog(x *model.VerifyLog) error
	GetVerifyLog(id string) (*model.VerifyLog, error)
	ListVerifyLogs() []*model.VerifyLog
	UpdateVerifyLog(x *model.VerifyLog) error
	DeleteVerifyLog(id string) error
	CreateRateRule(x *model.RateRule) error
	GetRateRule(id string) (*model.RateRule, error)
	ListRateRules() []*model.RateRule
	UpdateRateRule(x *model.RateRule) error
	DeleteRateRule(id string) error
	CreateBlacklist(x *model.Blacklist) error
	GetBlacklist(id string) (*model.Blacklist, error)
	ListBlacklists() []*model.Blacklist
	UpdateBlacklist(x *model.Blacklist) error
	DeleteBlacklist(id string) error
	CreateWhitelist(x *model.Whitelist) error
	GetWhitelist(id string) (*model.Whitelist, error)
	ListWhitelists() []*model.Whitelist
	UpdateWhitelist(x *model.Whitelist) error
	DeleteWhitelist(id string) error
}