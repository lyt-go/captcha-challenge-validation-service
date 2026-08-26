package service

import (
	"captcha/internal/model"
)


// countsByStatus 按状态统计数量。
func countsByStatus[T any](items []T, getStatus func(T) string, statuses []string) map[string]int {
	m := make(map[string]int, len(statuses)+1)
	for _, s := range statuses {
		m[s] = 0
	}
	for _, it := range items {
		m[getStatus(it)]++
	}
	return m
}

// OverviewStats 返回全局概览统计。
func (s *Service) OverviewStats() map[string]interface{} {
	res := map[string]interface{}{}
	captchas := s.store.ListCaptchas()
	res["captcha_total"] = len(captchas)
	res["captcha_by_status"] = countsByStatus(captchas, func(x *model.Captcha) string { return x.Status }, []string{"unused", "used", "expired"})
	scenes := s.store.ListScenes()
	res["scene_total"] = len(scenes)
	res["scene_by_status"] = countsByStatus(scenes, func(x *model.Scene) string { return x.Status }, []string{"active", "disabled"})
	verifyLogs := s.store.ListVerifyLogs()
	res["verifyLog_total"] = len(verifyLogs)
	rateRules := s.store.ListRateRules()
	res["rateRule_total"] = len(rateRules)
	res["rateRule_by_status"] = countsByStatus(rateRules, func(x *model.RateRule) string { return x.Status }, []string{"enabled", "disabled"})
	blacklists := s.store.ListBlacklists()
	res["blacklist_total"] = len(blacklists)
	res["blacklist_by_status"] = countsByStatus(blacklists, func(x *model.Blacklist) string { return x.Status }, []string{"active", "expired"})
	whitelists := s.store.ListWhitelists()
	res["whitelist_total"] = len(whitelists)
	res["whitelist_by_status"] = countsByStatus(whitelists, func(x *model.Whitelist) string { return x.Status }, []string{"active", "disabled"})
	return res
}