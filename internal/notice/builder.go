// Package notice 负责影响通告：构建、快照冻结、编辑裁决与订阅摘要。
package notice

import (
	"encoding/json"
	"fmt"
	"time"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// SnapshotEntry 是通告快照中的一条影响记录。
type SnapshotEntry struct {
	AssertionID   int64  `json:"assertion_id"`
	ClaimLabel    string `json:"claim_label"`
	Level         string `json:"level"`
	PathFingerprint string `json:"path_fingerprint"`
	Status        string `json:"status"`
}

// NoticeSnapshot 是通告快照：冻结生成时的边分类与影响清单。
// 已发布通告不可变，新引用只进入下一版通告。
type NoticeSnapshot struct {
	CorrectionID  int64            `json:"correction_id"`
	RootAssertions []string        `json:"root_assertions"`
	Impacts       []SnapshotEntry  `json:"impacts"`
	CycleTruncated bool            `json:"cycle_truncated"`
	GeneratedAt   string           `json:"generated_at"`
}

// Builder 负责从传播结果构建通告快照。
type Builder struct {
	st *store.Store
}

// NewBuilder 创建通告构建器。
func NewBuilder(st *store.Store) *Builder { return &Builder{st: st} }

// Build 从一次传播运行构建通告快照并落库。
// 若该更正已存在旧版通告，将其标记为已替代，并递增版本号。
func (b *Builder) Build(correctionID, runID int64, rootLabels []string, truncated bool) (*model.ImpactNotice, error) {
	impacts, err := b.st.GetImpactsByRun(runID)
	if err != nil {
		return nil, err
	}
	snap := NoticeSnapshot{
		CorrectionID:   correctionID,
		RootAssertions: rootLabels,
		Impacts:        make([]SnapshotEntry, 0, len(impacts)),
		CycleTruncated: truncated,
		GeneratedAt:    time.Now().Format(time.RFC3339),
	}
	for _, im := range impacts {
		label := b.labelOf(im.AssertionID)
		snap.Impacts = append(snap.Impacts, SnapshotEntry{
			AssertionID:   im.AssertionID,
			ClaimLabel:    label,
			Level:         string(im.Level),
			PathFingerprint: im.PathFinger,
			Status:        string(im.Status),
		})
	}
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return nil, err
	}

	version := 1
	if latest, err := b.st.LatestNotice(correctionID); err == nil && latest != nil {
		version = latest.Version + 1
		// 同一更正产生新通告后，让最新版本接替旧版本：
		// 旧通告冻结的快照内容不变，但其状态角色由新版本接管。
		if latest.Status == model.NPublished || latest.Status == model.NPendingConfirmation {
			if err := b.st.SupersedeNotice(latest.ID); err != nil {
				return nil, err
			}
		}
	}
	n := &model.ImpactNotice{
		CorrectionID: correctionID,
		Status:       model.NPendingConfirmation,
		SnapshotJSON: string(raw),
		Version:      version,
		CreatedAt:    time.Now(),
	}
	id, err := b.st.InsertNotice(n)
	if err != nil {
		return nil, err
	}
	n.ID = id
	return n, nil
}

// labelOf 返回断言的展示标签；失败时降级为数字 ID。
func (b *Builder) labelOf(assertionID int64) string {
	a, err := b.st.GetAssertion(assertionID)
	if err != nil || a == nil {
		return fmt.Sprintf("a#%d", assertionID)
	}
	return model.AssertionKey(a.ClaimKey, a.VersionID)
}

// Publish 发布通告：冻结为终态。只有待确认的通告可发布。
func (b *Builder) Publish(noticeID int64) (*model.ImpactNotice, error) {
	n, err := b.st.GetNotice(noticeID)
	if err != nil {
		return nil, err
	}
	if n == nil {
		return nil, model.ErrNotFound("影响通告")
	}
	if n.Status != model.NPendingConfirmation {
		return nil, model.ErrStateMachine(fmt.Sprintf("通告状态 %s 不可发布", n.Status))
	}
	now := time.Now()
	if err := b.st.UpdateNoticeStatus(noticeID, model.NPublished, &now); err != nil {
		return nil, err
	}
	n.Status = model.NPublished
	n.PublishedAt = now
	return n, nil
}
