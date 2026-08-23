package httpapi

import (
	"net/http"
	"strconv"

	"task176-citeprop/internal/model"
)

// createVersionReq 是创建文献版本的请求体。
type createVersionReq struct {
	LogicalID  string `json:"logical_id"`
	Title      string `json:"title"`
	Venue      string `json:"venue"`
	Discipline string `json:"discipline"`
	Digest     string `json:"digest"`
}

func (s *Server) handleCreateVersion(w http.ResponseWriter, r *http.Request) {
	var req createVersionReq
	if err := decodeJSON(r, &req); err != nil {
		fail(w, model.ErrInvalid("请求体解析失败: "+err.Error()))
		return
	}
	v, err := s.svc.CreateVersion(req.LogicalID, req.Title, req.Venue, req.Discipline, req.Digest)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusCreated, map[string]any{"success": true, "version": v})
}

func (s *Server) handleListVersions(w http.ResponseWriter, r *http.Request) {
	status := queryString(r, "status", "")
	limit := queryInt(r, "page_size", 50)
	offset := queryInt(r, "offset", 0)
	items, err := s.svc.Registry.List(status, limit, offset)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "items": items, "count": len(items)})
}

func (s *Server) handleGetVersion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法版本 ID"))
		return
	}
	v, err := s.svc.Registry.Get(id)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "version": v})
}

func (s *Server) handleRegisterVersion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法版本 ID"))
		return
	}
	v, err := s.svc.RegisterVersion(id)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "version": v})
}

func (s *Server) handleCorrectVersion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法版本 ID"))
		return
	}
	// 仅切换状态为已更正；完整的更正传播通过 POST /api/corrections 发起。
	v, err := s.svc.Registry.CorrectVersion(id)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "version": v})
}

func (s *Server) handleWithdrawVersion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法版本 ID"))
		return
	}
	v, err := s.svc.Registry.WithdrawVersion(id)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "version": v})
}
