package handler

import (
	"net/http"

	"captcha/internal/model"
	"captcha/pkg/httpx"
)


func (s *Server) registerCaptchaRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/captchas", s.createCaptcha)
	mux.HandleFunc("GET /api/captchas", s.listCaptcha)
	mux.HandleFunc("GET /api/captchas/{id}", s.getCaptcha)
	mux.HandleFunc("PUT /api/captchas/{id}", s.updateCaptcha)
	mux.HandleFunc("DELETE /api/captchas/{id}", s.deleteCaptcha)
	mux.HandleFunc("POST /api/captchas/{id}/transition", s.transitionCaptcha)
}

type captchaRequest struct {
	SceneID string `json:"scene_id"`
	Code string `json:"code"`
	Target string `json:"target"`
	AttemptCount int `json:"attempt_count"`
	Kind string `json:"kind"`
}

func (s *Server) createCaptcha(w http.ResponseWriter, r *http.Request) {
	var req captchaRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateCaptcha(model.Captcha{SceneID: req.SceneID, Code: req.Code, Target: req.Target, AttemptCount: req.AttemptCount, Kind: req.Kind})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listCaptcha(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CaptchaFilter{
		SceneID: r.URL.Query().Get("scene_id"),
		Kind: r.URL.Query().Get("kind"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListCaptchas(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCaptcha(w http.ResponseWriter, r *http.Request) {
	x, err := s.svc.GetCaptcha(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) updateCaptcha(w http.ResponseWriter, r *http.Request) {
	var req captchaRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateCaptcha(r.PathValue("id"), model.Captcha{SceneID: req.SceneID, Code: req.Code, Target: req.Target, AttemptCount: req.AttemptCount, Kind: req.Kind})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteCaptcha(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteCaptcha(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type captchaTransitionRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionCaptcha(w http.ResponseWriter, r *http.Request) {
	var req captchaTransitionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionCaptcha(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}