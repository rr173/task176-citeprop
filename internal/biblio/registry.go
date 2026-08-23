// Package biblio 维护文献版本：登记、更正、撤回与指纹。
package biblio

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// Registry 负责文献版本生命周期管理。
type Registry struct {
	st *store.Store
}

// NewRegistry 创建书目注册器。
func NewRegistry(st *store.Store) *Registry { return &Registry{st: st} }

// CreateVersion 创建草稿版本。指纹由内容摘要生成，同指纹并发请求
// 通过唯一约束收敛到既有版本。
func (r *Registry) CreateVersion(logicalID, title, venue, discipline, digest string) (*model.LiteratureVersion, error) {
	if title == "" {
		return nil, model.ErrEmptyTitle
	}
	// 将学科名（全称或前缀，如 "chemistry"/"CHEM"）统一解析为
	// 规范前缀；解析失败即未知学科。规范前缀随后与逻辑标识前缀
	// 一并经 NormalizeLogicalID 收敛，保证跨学科文献参与传播时，
	// 其逻辑标识前缀与版本学科字段取同一规范形式。
	prefix := LookupDiscipline(discipline)
	if prefix == "" {
		return nil, model.ErrInvalid("未知学科，无法登记文献")
	}
	normID, err := model.NormalizeLogicalID(logicalID, prefix)
	if err != nil {
		return nil, err
	}
	versionNo, err := r.st.NextVersionNo(normID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	v := &model.LiteratureVersion{
		LogicalID:   normID,
		Fingerprint: Fingerprint(normID, versionNo, digest),
		Title:       title,
		Venue:       venue,
		Discipline:  prefix,
		Status:      model.VDraft,
		VersionNo:   versionNo,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	id, err := r.st.InsertVersion(v)
	if err != nil {
		// 指纹冲突：同指纹已存在，返回既有版本（收敛）。
		if existing, e2 := r.st.GetVersionByFingerprint(v.Fingerprint); e2 == nil && existing != nil {
			return existing, nil
		}
		return nil, err
	}
	v.ID = id
	return v, nil
}

// RegisterVersion 将草稿登记为可被引用状态。
func (r *Registry) RegisterVersion(id int64) (*model.LiteratureVersion, error) {
	v, err := r.st.GetVersion(id)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, model.ErrNotFound("文献版本")
	}
	if !v.Status.CanRegister() {
		return nil, model.ErrStateMachine(fmt.Sprintf("版本当前状态 %s 不可登记", v.Status))
	}
	now := time.Now()
	if err := r.st.UpdateVersionStatus(id, model.VRegistered, now); err != nil {
		return nil, err
	}
	v.Status = model.VRegistered
	v.UpdatedAt = now
	return v, nil
}

// CorrectVersion 对已登记版本发布更正：状态转已更正。
// 更正本身由 service 层创建 Correction 事件并触发传播。
func (r *Registry) CorrectVersion(id int64) (*model.LiteratureVersion, error) {
	v, err := r.st.GetVersion(id)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, model.ErrNotFound("文献版本")
	}
	if !v.Status.CanCorrect() {
		return nil, model.ErrStateMachine(fmt.Sprintf("版本当前状态 %s 不可发布更正", v.Status))
	}
	now := time.Now()
	if err := r.st.UpdateVersionStatus(id, model.VCorrected, now); err != nil {
		return nil, err
	}
	v.Status = model.VCorrected
	v.UpdatedAt = now
	return v, nil
}

// WithdrawVersion 撤回版本：已登记或已更正均可撤回。
func (r *Registry) WithdrawVersion(id int64) (*model.LiteratureVersion, error) {
	v, err := r.st.GetVersion(id)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, model.ErrNotFound("文献版本")
	}
	if !v.Status.CanWithdraw() {
		return nil, model.ErrStateMachine(fmt.Sprintf("版本当前状态 %s 不可撤回", v.Status))
	}
	now := time.Now()
	if err := r.st.UpdateVersionStatus(id, model.VWithdrawn, now); err != nil {
		return nil, err
	}
	v.Status = model.VWithdrawn
	v.UpdatedAt = now
	return v, nil
}

// Get 查询版本。
func (r *Registry) Get(id int64) (*model.LiteratureVersion, error) {
	v, err := r.st.GetVersion(id)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, model.ErrNotFound("文献版本")
	}
	return v, nil
}

// List 分页列出版本。
func (r *Registry) List(status string, limit, offset int) ([]*model.LiteratureVersion, error) {
	if limit <= 0 {
		limit = 50
	}
	return r.st.ListVersions(status, limit, offset)
}

// Fingerprint 计算版本内容指纹：逻辑 ID + 版本号 + 内容摘要。
func Fingerprint(logicalID string, versionNo int, digest string) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s#%d#%s", logicalID, versionNo, digest)
	return hex.EncodeToString(h.Sum(nil))
}
