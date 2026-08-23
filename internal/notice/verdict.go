package notice

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// VerdictService 处理编辑对影响的裁决：
//   - confirm：确认影响成立；
//   - miscite：将该影响的根路径引用边标记为误连，重算后影响减少；
//   - contest：提出争议；若另一编辑作出相反裁决，保留争议记录。
type VerdictService struct {
	st *store.Store
}

// NewVerdictService 创建裁决服务。
func NewVerdictService(st *store.Store) *VerdictService { return &VerdictService{st: st} }

// Submit 提交一条编辑决定。
// 返回创建的决定；若触发争议，同时返回争议对象。
func (v *VerdictService) Submit(impactID int64, editor string, decision model.Decision, note string) (*model.EditorVerdict, *model.Dispute, error) {
	im, err := v.st.GetImpact(impactID)
	if err != nil {
		return nil, nil, err
	}
	if im == nil {
		return nil, nil, model.ErrNotFound("影响")
	}
	vd := &model.EditorVerdict{
		ImpactID:  impactID,
		Editor:    editor,
		Decision:  decision,
		Note:      note,
		CreatedAt: time.Now(),
	}
	if _, err := v.st.InsertVerdict(vd); err != nil {
		return nil, nil, err
	}
	if err := v.st.ResolveImpact(impactID, time.Now()); err != nil {
		return nil, nil, err
	}

	// 争议检测：两位编辑对同一路径相反裁决。
	var dispute *model.Dispute
	if decision == model.DContest {
		// contest 本身即争议。
		dispute, _ = v.ensureDispute(impactID, editor)
	} else {
		prev, err := v.st.LatestVerdict(impactID)
		if err == nil && prev != nil && prev.ID != vd.ID && prev.Editor != editor && prev.Decision != decision {
			dispute, _ = v.ensureDispute(impactID, fmt.Sprintf("%s<->%s", prev.Editor, editor))
		}
	}
	return vd, dispute, nil
}

// ensureDispute 确保某影响存在未决争议（幂等）。
func (v *VerdictService) ensureDispute(impactID int64, pair string) (*model.Dispute, error) {
	open, err := v.st.GetOpenDisputes()
	if err != nil {
		return nil, err
	}
	for _, d := range open {
		if d.ImpactID == impactID && d.Status == model.DOpen {
			return d, nil
		}
	}
	parts := splitPair(pair)
	d := &model.Dispute{
		ImpactID:  impactID,
		EditorA:   parts[0],
		EditorB:   parts[1],
		Status:    model.DOpen,
		CreatedAt: time.Now(),
	}
	id, err := v.st.InsertDispute(d)
	if err != nil {
		return nil, err
	}
	d.ID = id
	return d, nil
}

func splitPair(pair string) []string {
	if a, b, ok := strings.Cut(pair, "<->"); ok {
		return []string{a, b}
	}
	return []string{pair, "unknown"}
}

// OpenDisputes 列出全部未决争议。
func (v *VerdictService) OpenDisputes() ([]*model.Dispute, error) {
	return v.st.GetOpenDisputes()
}

// ResolveDispute 关闭一条争议。
func (v *VerdictService) ResolveDispute(disputeID int64) error {
	return v.st.ResolveDispute(disputeID)
}

// Verdicts 列出某影响的全部决定。
func (v *VerdictService) Verdicts(impactID int64) ([]*model.EditorVerdict, error) {
	return v.st.GetVerdictsByImpact(impactID)
}

// SnapshotOf 反序列化通告快照（供展示与比对）。
func SnapshotOf(n *model.ImpactNotice) (*NoticeSnapshot, error) {
	var s NoticeSnapshot
	if err := json.Unmarshal([]byte(n.SnapshotJSON), &s); err != nil {
		return nil, err
	}
	return &s, nil
}
