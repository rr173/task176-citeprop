// Package assertion 维护断言（语义单元）生命周期：登记、质疑、确认、撤销。
package assertion

import (
	"fmt"
	"strings"
	"time"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// Manager 负责断言生命周期管理。
type Manager struct {
	st *store.Store
}

// NewManager 创建断言管理器。
func NewManager(st *store.Store) *Manager { return &Manager{st: st} }

// Create 在指定版本下登记一条断言。仅已登记版本的断言可作为引用目标；
// 无来源断言（未登记版本下的断言）一律拒绝。
func (m *Manager) Create(versionID int64, claimKey, text string) (*model.Assertion, error) {
	key := strings.TrimSpace(claimKey)
	if key == "" {
		return nil, model.ErrEmptyClaimKey
	}
	if strings.TrimSpace(text) == "" {
		return nil, model.ErrEmptyClaimText
	}
	now := time.Now()
	a := &model.Assertion{
		VersionID: versionID,
		ClaimKey:  key,
		Text:      strings.TrimSpace(text),
		Status:    model.AActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
	id, err := m.st.InsertAssertion(a)
	if err != nil {
		return nil, model.AsDomain(err)
	}
	a.ID = id
	return a, nil
}

// Challenge 将断言标记为受质疑：由更正传播波及触发，仅有效断言可质疑。
func (m *Manager) Challenge(id int64) (*model.Assertion, error) {
	a, err := m.st.GetAssertion(id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, model.ErrNotFound("断言")
	}
	if !a.Status.CanChallenge() {
		return nil, model.ErrStateMachine(fmt.Sprintf("断言状态 %s 不可标记受质疑", a.Status))
	}
	now := time.Now()
	if err := m.st.UpdateAssertionStatus(id, model.AChallenged, now); err != nil {
		return nil, err
	}
	a.Status = model.AChallenged
	a.UpdatedAt = now
	return a, nil
}

// Confirm 确认断言仍成立（编辑复核后结论）。受质疑或待复核均可确认。
func (m *Manager) Confirm(id int64) (*model.Assertion, error) {
	a, err := m.st.GetAssertion(id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, model.ErrNotFound("断言")
	}
	if !a.Status.CanConfirm() {
		return nil, model.ErrStateMachine(fmt.Sprintf("断言状态 %s 不可确认", a.Status))
	}
	now := time.Now()
	if err := m.st.UpdateAssertionStatus(id, model.AConfirmed, now); err != nil {
		return nil, err
	}
	a.Status = model.AConfirmed
	a.UpdatedAt = now
	return a, nil
}

// Revoke 撤销断言：确认其不再成立。受质疑或待复核可撤销。
func (m *Manager) Revoke(id int64) (*model.Assertion, error) {
	a, err := m.st.GetAssertion(id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, model.ErrNotFound("断言")
	}
	if !a.Status.CanRevoke() {
		return nil, model.ErrStateMachine(fmt.Sprintf("断言状态 %s 不可撤销", a.Status))
	}
	now := time.Now()
	if err := m.st.UpdateAssertionStatus(id, model.ARevoked, now); err != nil {
		return nil, err
	}
	a.Status = model.ARevoked
	a.UpdatedAt = now
	return a, nil
}

// Get 查询断言。
func (m *Manager) Get(id int64) (*model.Assertion, error) {
	a, err := m.st.GetAssertion(id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, model.ErrNotFound("断言")
	}
	return a, nil
}

// ListByVersion 列出某版本下的全部断言。
func (m *Manager) ListByVersion(versionID int64) ([]*model.Assertion, error) {
	return m.st.GetAssertionsByVersion(versionID)
}

// List 分页列出断言，可按状态过滤。
func (m *Manager) List(status string, limit, offset int) ([]*model.Assertion, error) {
	if limit <= 0 {
		limit = 50
	}
	return m.st.ListAssertions(status, limit, offset)
}
