package httpapi

import (
	"net/http"
	"strconv"

	"task176-citeprop/internal/model"
)

// createCitationReq 是登记引用边的请求体。
type createCitationReq struct {
	SourceAssertion int64  `json:"source_assertion"`
	TargetAssertion int64  `json:"target_assertion"`
	Relation        string `json:"relation"`
}

func (s *Server) handleCreateCitation(w http.ResponseWriter, r *http.Request) {
	var req createCitationReq
	if err := decodeJSON(r, &req); err != nil {
		fail(w, model.ErrInvalid("请求体解析失败"))
		return
	}
	relation := model.Relation(req.Relation)
	if !model.ValidRelation(relation) {
		fail(w, model.ErrInvalid("非法引用关系分类"))
		return
	}
	e, err := s.svc.AddCitation(req.SourceAssertion, req.TargetAssertion, relation)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusCreated, map[string]any{"success": true, "citation": e})
}

func (s *Server) handleListCitations(w http.ResponseWriter, r *http.Request) {
	target := int64(queryInt(r, "target", 0))
	limit := queryInt(r, "limit", 50)
	offset := queryInt(r, "offset", 0)
	items, err := s.svc.Edges.List(target, limit, offset)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "items": items, "count": len(items)})
}

func (s *Server) handleGetCitation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法引用边 ID"))
		return
	}
	e, err := s.svc.Edges.Get(id)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "citation": e})
}

// reclassifyReq 是重分类请求体。
type reclassifyReq struct {
	Relation string `json:"relation"`
}

func (s *Server) handleReclassifyCitation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法引用边 ID"))
		return
	}
	var req reclassifyReq
	if err := decodeJSON(r, &req); err != nil {
		fail(w, model.ErrInvalid("请求体解析失败"))
		return
	}
	e, err := s.svc.Edges.Reclassify(id, model.Relation(req.Relation))
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "citation": e})
}

// misciteReq 是误连标记请求体。
type misciteReq struct {
	Note string `json:"note"`
}

func (s *Server) handleMarkMiscited(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法引用边 ID"))
		return
	}
	var req misciteReq
	_ = decodeJSON(r, &req) // note 可选
	e, err := s.svc.Edges.MarkMiscited(id, req.Note)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "citation": e})
}
