package httpapi

import (
	"net/http"
	"strconv"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/notice"
)

func (s *Server) handlePublishNotice(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法通告 ID"))
		return
	}
	n, err := s.svc.Notices.Publish(id)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "notice": n})
}

func (s *Server) handleListNotices(w http.ResponseWriter, r *http.Request) {
	correctionID := int64(queryInt(r, "correction", 0))
	if correctionID > 0 {
		items, err := s.svc.Store().GetNoticesByCorrection(correctionID)
		if err != nil {
			fail(w, err)
			return
		}
		ok(w, http.StatusOK, map[string]any{"success": true, "items": items, "count": len(items)})
		return
	}
	// 未指定更正时：返回全部更正的最新通告。
	corrections, err := s.svc.Store().ListCorrections(1000, 0)
	if err != nil {
		fail(w, err)
		return
	}
	var items []*model.ImpactNotice
	for _, c := range corrections {
		if latest, err := s.svc.Store().LatestNotice(c.ID); err == nil && latest != nil {
			items = append(items, latest)
		}
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "items": items, "count": len(items)})
}

func (s *Server) handleGetNotice(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, model.ErrInvalid("非法通告 ID"))
		return
	}
	n, err := s.svc.Store().GetNotice(id)
	if err != nil {
		fail(w, err)
		return
	}
	if n == nil {
		fail(w, model.ErrNotFound("影响通告"))
		return
	}
	snap, err := notice.SnapshotOf(n)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "notice": n, "snapshot": snap})
}

func (s *Server) handleCreateSubscription(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Subscriber string `json:"subscriber"`
		Discipline string `json:"discipline"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, model.ErrInvalid("请求体解析失败"))
		return
	}
	sub, err := s.svc.Digests.CreateSubscription(req.Subscriber, req.Discipline)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusCreated, map[string]any{"success": true, "subscription": sub})
}

func (s *Server) handleBuildDigest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SubscriptionID int64 `json:"subscription_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, model.ErrInvalid("请求体解析失败"))
		return
	}
	dig, err := s.svc.Digests.BuildDigest(req.SubscriptionID)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusCreated, map[string]any{"success": true, "digest": dig})
}

func (s *Server) handleListDigests(w http.ResponseWriter, r *http.Request) {
	subID := int64(queryInt(r, "subscription", 0))
	if subID == 0 {
		fail(w, model.ErrInvalid("缺少 subscription 参数"))
		return
	}
	items, err := s.svc.Digests.Digests(subID)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "items": items, "count": len(items)})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.Stats()
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"success": true, "stats": stats})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ok(w, http.StatusOK, map[string]any{"success": true, "service": "citeprop", "status": "ok"})
}
