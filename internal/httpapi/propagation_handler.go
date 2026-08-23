package httpapi

import (
	"net/http"
	"strconv"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/propagate"
)

// correctionReq 是发布更正的请求体。
type correctionReq struct {
	VersionID int64  `json:"version_id"`
	Reason    string `json:"reason"`
}

func (s *Server) handlePublishCorrection(w http.ResponseWriter, r *http.Request) {
	var req correctionReq
	if err := decodeJSON(r, &req); err != nil {
		fail(w, model.ErrInvalid("请求体解析失败"))
		return
	}
	if req.Reason == "" {
		fail(w, model.ErrInvalid("更正原因不能为空"))
		return
	}
	result, err := s.svc.PublishCorrection(req.VersionID, req.Reason)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusCreated, map[string]any{"success": true, "result": result})
}

func (s *Server) handleListCorrections(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 50)
	offset := queryInt(r, "offset", 0)
	items, err := s.svc.Store().ListCorrections(limit, offset)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "items": items, "count": len(items)})
}

func (s *Server) handleGetCorrection(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法更正 ID"))
		return
	}
	c, err := s.svc.Store().GetCorrection(id)
	if err != nil {
		fail(w, err)
		return
	}
	if c == nil {
		fail(w, model.ErrNotFound("更正"))
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "correction": c})
}

func (s *Server) handleGetRun(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法运行 ID"))
		return
	}
	run, err := s.svc.Store().GetRun(id)
	if err != nil {
		fail(w, err)
		return
	}
	if run == nil {
		fail(w, model.ErrNotFound("传播运行"))
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "run": run})
}

func (s *Server) handleRunImpacts(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法运行 ID"))
		return
	}
	items, err := s.svc.Store().GetImpactsByRun(id)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "items": items, "count": len(items)})
}

// ImpactPathView 是路径查询的展示结构。
type ImpactPathView struct {
	Impact *model.Impact      `json:"impact"`
	Proof  *model.ImpactProof `json:"proof"`
	Pruned *model.ImpactProof `json:"pruned_proof"`
}

func (s *Server) handleImpactPath(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法影响 ID"))
		return
	}
	im, err := s.svc.Store().GetImpact(id)
	if err != nil {
		fail(w, err)
		return
	}
	if im == nil {
		fail(w, model.ErrNotFound("影响"))
		return
	}
	edges, err := s.svc.Store().GetPathEdges(id)
	if err != nil {
		fail(w, err)
		return
	}
	proof := s.rebuildProof(edges, im)
	pruned := propagate.PruneProof(proof, propagate.DefaultPrune())
	ok(w, http.StatusOK, map[string]any{"success": true, "impact": im, "proof": proof, "pruned_proof": pruned})
}

// rebuildProof 从持久化路径边重建影响证明。
func (s *Server) rebuildProof(edges []model.PathEdge, im *model.Impact) *model.ImpactProof {
	p := &model.ImpactProof{
		TargetAssertion: "a#" + strconv.FormatInt(im.AssertionID, 10),
		Level:           im.Level,
	}
	for _, pe := range edges {
		e, err := s.svc.Store().GetCitation(pe.EdgeID)
		if err != nil || e == nil {
			continue
		}
		p.Edges = append(p.Edges, model.ProofEdge{
			EdgeID:   e.ID,
			Relation: string(e.Relation),
			From:     s.labelOf(e.SourceAssertion),
			To:       s.labelOf(e.TargetAssertion),
		})
	}
	if len(p.Edges) > 0 {
		p.RootAssertion = p.Edges[len(p.Edges)-1].To
	}
	return p
}

// labelOf 返回断言的展示标签；失败时降级为数字 ID。
func (s *Server) labelOf(assertionID int64) string {
	a, err := s.svc.Store().GetAssertion(assertionID)
	if err != nil || a == nil {
		return "a#" + strconv.FormatInt(assertionID, 10)
	}
	return model.AssertionKey(a.ClaimKey, a.VersionID)
}

func (s *Server) handleSubmitVerdict(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法影响 ID"))
		return
	}
	var req struct {
		Editor   string `json:"editor"`
		Decision string `json:"decision"`
		Note     string `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, model.ErrInvalid("请求体解析失败"))
		return
	}
	vd, dispute, err := s.svc.Verdicts.Submit(id, req.Editor, model.Decision(req.Decision), req.Note)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusCreated, map[string]any{"success": true, "verdict": vd, "dispute": dispute})
}

func (s *Server) handleListDisputes(w http.ResponseWriter, r *http.Request) {
	items, err := s.svc.Verdicts.OpenDisputes()
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "items": items, "count": len(items)})
}
