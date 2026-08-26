package handler

import (
	"net/http"

	"captcha/internal/model"
	"captcha/pkg/httpx"
)


func (s *Server) registerBlacklistRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/blacklist", s.createBlacklist)
	mux.HandleFunc("GET /api/blacklist", s.listBlacklist)
	mux.HandleFunc("GET /api/blacklist/{id}", s.getBlacklist)
	mux.HandleFunc("PUT /api/blacklist/{id}", s.updateBlacklist)
	mux.HandleFunc("DELETE /api/blacklist/{id}", s.deleteBlacklist)
	mux.HandleFunc("POST /api/blacklist/{id}/transition", s.transitionBlacklist)
}

type blacklistRequest struct {
	Target string `json:"target"`
	Reason string `json:"reason"`
}

func (s *Server) createBlacklist(w http.ResponseWriter, r *http.Request) {
	var req blacklistRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateBlacklist(model.Blacklist{Target: req.Target, Reason: req.Reason})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listBlacklist(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.BlacklistFilter{
		Status: r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListBlacklists(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getBlacklist(w http.ResponseWriter, r *http.Request) {
	x, err := s.svc.GetBlacklist(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) updateBlacklist(w http.ResponseWriter, r *http.Request) {
	var req blacklistRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateBlacklist(r.PathValue("id"), model.Blacklist{Target: req.Target, Reason: req.Reason})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteBlacklist(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteBlacklist(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type blacklistTransitionRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionBlacklist(w http.ResponseWriter, r *http.Request) {
	var req blacklistTransitionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionBlacklist(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}