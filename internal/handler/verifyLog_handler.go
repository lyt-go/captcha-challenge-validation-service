package handler

import (
	"net/http"

	"captcha/internal/model"
	"captcha/pkg/httpx"
)


func (s *Server) registerVerifyLogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/verify-logs", s.createVerifyLog)
	mux.HandleFunc("GET /api/verify-logs", s.listVerifyLog)
	mux.HandleFunc("GET /api/verify-logs/{id}", s.getVerifyLog)
	mux.HandleFunc("PUT /api/verify-logs/{id}", s.updateVerifyLog)
	mux.HandleFunc("DELETE /api/verify-logs/{id}", s.deleteVerifyLog)
}

type verifyLogRequest struct {
	CaptchaID string `json:"captcha_id"`
	SceneID string `json:"scene_id"`
	Target string `json:"target"`
	ErrorMsg string `json:"error_msg"`
	VerifyStatus string `json:"verify_status"`
}

func (s *Server) createVerifyLog(w http.ResponseWriter, r *http.Request) {
	var req verifyLogRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateVerifyLog(model.VerifyLog{CaptchaID: req.CaptchaID, SceneID: req.SceneID, Target: req.Target, ErrorMsg: req.ErrorMsg, VerifyStatus: req.VerifyStatus})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listVerifyLog(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.VerifyLogFilter{
		CaptchaID: r.URL.Query().Get("captcha_id"),
		SceneID: r.URL.Query().Get("scene_id"),
		VerifyStatus: r.URL.Query().Get("verify_status"),
	}
	items, total, err := s.svc.ListVerifyLogs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getVerifyLog(w http.ResponseWriter, r *http.Request) {
	x, err := s.svc.GetVerifyLog(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) updateVerifyLog(w http.ResponseWriter, r *http.Request) {
	var req verifyLogRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateVerifyLog(r.PathValue("id"), model.VerifyLog{CaptchaID: req.CaptchaID, SceneID: req.SceneID, Target: req.Target, ErrorMsg: req.ErrorMsg, VerifyStatus: req.VerifyStatus})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteVerifyLog(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteVerifyLog(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
