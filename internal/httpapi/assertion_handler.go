package httpapi

import (
	"net/http"
	"strconv"

	"task176-citeprop/internal/model"
)

// createAssertionReq 是登记断言的请求体。
type createAssertionReq struct {
	VersionID int64  `json:"version_id"`
	ClaimKey  string `json:"claim_key"`
	Text      string `json:"text"`
}

func (s *Server) handleCreateAssertion(w http.ResponseWriter, r *http.Request) {
	var req createAssertionReq
	if err := decodeJSON(r, &req); err != nil {
		fail(w, model.ErrInvalid("请求体解析失败"))
		return
	}
	a, err := s.svc.AddAssertion(req.VersionID, req.ClaimKey, req.Text)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusCreated, map[string]any{"success": true, "assertion": a})
}

func (s *Server) handleListAssertions(w http.ResponseWriter, r *http.Request) {
	status := queryString(r, "status", "")
	limit := queryInt(r, "limit", 50)
	offset := queryInt(r, "offset", 0)
	items, err := s.svc.Assertions.List(status, limit, offset)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "items": items, "count": len(items)})
}

func (s *Server) handleGetAssertion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法断言 ID"))
		return
	}
	a, err := s.svc.Assertions.Get(id)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "assertion": a})
}

// challengeReq 携带可选说明。
type challengeReq struct {
	Note string `json:"note"`
}

func (s *Server) handleChallengeAssertion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法断言 ID"))
		return
	}
	a, err := s.svc.Assertions.Challenge(id)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "assertion": a})
}

func (s *Server) handleConfirmAssertion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法断言 ID"))
		return
	}
	a, err := s.svc.Assertions.Confirm(id)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "assertion": a})
}

func (s *Server) handleRevokeAssertion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法断言 ID"))
		return
	}
	a, err := s.svc.Assertions.Revoke(id)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "assertion": a})
}
