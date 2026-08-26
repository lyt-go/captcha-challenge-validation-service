package handler

import (
	"net/http"

	"captcha/internal/model"
	"captcha/pkg/httpx"
)


func (s *Server) registerWhitelistRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/whitelist", s.createWhitelist)
	mux.HandleFunc("GET /api/whitelist", s.listWhitelist)
	mux.HandleFunc("GET /api/whitelist/{id}", s.getWhitelist)
	mux.HandleFunc("PUT /api/whitelist/{id}", s.updateWhitelist)
	mux.HandleFunc("DELETE /api/whitelist/{id}", s.deleteWhitelist)
	mux.HandleFunc("POST /api/whitelist/{id}/transition", s.transitionWhitelist)
}

type whitelistRequest struct {
	Target string `json:"target"`
	Remark string `json:"remark"`
}

func (s *Server) createWhitelist(w http.ResponseWriter, r *http.Request) {
	var req whitelistRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateWhitelist(model.Whitelist{Target: req.Target, Remark: req.Remark})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listWhitelist(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.WhitelistFilter{
		Status: r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListWhitelists(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getWhitelist(w http.ResponseWriter, r *http.Request) {
	x, err := s.svc.GetWhitelist(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) updateWhitelist(w http.ResponseWriter, r *http.Request) {
	var req whitelistRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateWhitelist(r.PathValue("id"), model.Whitelist{Target: req.Target, Remark: req.Remark})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteWhitelist(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteWhitelist(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type whitelistTransitionRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionWhitelist(w http.ResponseWriter, r *http.Request) {
	var req whitelistTransitionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionWhitelist(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}