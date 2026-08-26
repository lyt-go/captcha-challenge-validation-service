package handler

import (
	"net/http"

	"captcha/internal/model"
	"captcha/pkg/httpx"
)


func (s *Server) registerRateRuleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/rate-rules", s.createRateRule)
	mux.HandleFunc("GET /api/rate-rules", s.listRateRule)
	mux.HandleFunc("GET /api/rate-rules/{id}", s.getRateRule)
	mux.HandleFunc("PUT /api/rate-rules/{id}", s.updateRateRule)
	mux.HandleFunc("DELETE /api/rate-rules/{id}", s.deleteRateRule)
	mux.HandleFunc("POST /api/rate-rules/{id}/transition", s.transitionRateRule)
}

type rateRuleRequest struct {
	SceneID string `json:"scene_id"`
	WindowSeconds int `json:"window_seconds"`
	MaxCount int `json:"max_count"`
}

func (s *Server) createRateRule(w http.ResponseWriter, r *http.Request) {
	var req rateRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateRateRule(model.RateRule{SceneID: req.SceneID, WindowSeconds: req.WindowSeconds, MaxCount: req.MaxCount})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listRateRule(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RateRuleFilter{
		SceneID: r.URL.Query().Get("scene_id"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListRateRules(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRateRule(w http.ResponseWriter, r *http.Request) {
	x, err := s.svc.GetRateRule(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) updateRateRule(w http.ResponseWriter, r *http.Request) {
	var req rateRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateRateRule(r.PathValue("id"), model.RateRule{SceneID: req.SceneID, WindowSeconds: req.WindowSeconds, MaxCount: req.MaxCount})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteRateRule(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteRateRule(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type rateRuleTransitionRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionRateRule(w http.ResponseWriter, r *http.Request) {
	var req rateRuleTransitionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionRateRule(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}