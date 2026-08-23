package assertion

import (
	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// Validator 校验断言与引用边之间的合法性约束：
// 跨学科标识冲突、无来源断言、自引用环、已撤回版本新增支持边。
type Validator struct {
	st *store.Store
}

// NewValidator 创建校验器。
func NewValidator(st *store.Store) *Validator { return &Validator{st: st} }

// CanAddSupportingEdge 检查是否允许在 source 断言与 target 断言之间新增引用边。
//
// 规则：
//   - 源与目标必须是不同断言（拒绝自引用环）。
//   - 目标断言必须挂载在已登记版本的文献上（无来源断言拒绝）。
//   - 若目标断言属于已撤回版本，禁止新增任何引用边
//     （直接支持/方法依赖/背景；误连边仅记录，不受版本状态限制）。
func (v *Validator) CanAddSupportingEdge(sourceID, targetID int64, relation model.Relation) error {
	if sourceID == targetID {
		return model.ErrSelfReference
	}
	target, err := v.st.GetAssertion(targetID)
	if err != nil {
		return err
	}
	if target == nil {
		return model.ErrNotFound("目标断言")
	}
	if relation == model.RMiscited {
		// 误连边只做记录，不做传播，也不受版本状态限制。
		return nil
	}
	version, err := v.st.GetVersion(target.VersionID)
	if err != nil {
		return err
	}
	if version == nil {
		return model.ErrNotFound("目标版本")
	}
	switch version.Status {
	case model.VWithdrawn:
		// 已撤回版本不再可信，禁止作为引用目标新增支持边。
		return model.ErrRevokedSource
	case model.VRegistered, model.VCorrected:
		// 已登记或已更正版本可被引用。
		return nil
	default:
		// draft 等未登记状态不可被引用。
		return model.ErrUnregistered
	}
}

// SameVersion 判断两条断言是否属于同一文献版本。
func (v *Validator) SameVersion(a, b int64) (bool, error) {
	aa, err := v.st.GetAssertion(a)
	if err != nil || aa == nil {
		return false, model.ErrNotFound("断言")
	}
	bb, err := v.st.GetAssertion(b)
	if err != nil || bb == nil {
		return false, model.ErrNotFound("断言")
	}
	return aa.VersionID == bb.VersionID, nil
}
