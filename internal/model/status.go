package model

import "fmt"

// VStatus 是文献版本状态机。
// draft → registered → corrected / withdrawn。
type VStatus string

const (
	VDraft     VStatus = "draft"     // 草稿，尚未登记
	VRegistered VStatus = "registered" // 已登记，可被引用
	VCorrected  VStatus = "corrected"  // 已更正，更正内容已发布
	VWithdrawn  VStatus = "withdrawn"  // 已撤回，不再可信
)

// AStatus 是断言状态机。
// active → challenged → pending_review → confirmed / revoked。
type AStatus string

const (
	AActive       AStatus = "active"        // 有效
	AChallenged   AStatus = "challenged"    // 受质疑（由更正波及）
	APendingReview AStatus = "pending_review" // 待复核
	AConfirmed    AStatus = "confirmed"     // 已确认仍成立
	ARevoked      AStatus = "revoked"       // 已撤销
)

// Relation 是引用边分类。
type Relation string

const (
	RDirectSupport    Relation = "direct_support"    // 直接支持：结论待复核
	RMethodDependency Relation = "method_dependency" // 方法依赖：复现实验待确认
	RBackground       Relation = "background"        // 仅背景引用：只保留提示
	RMiscited         Relation = "miscited"          // 误连，不参与传播
)

// CStatus 是更正事件状态。
type CStatus string

const (
	COpened     CStatus = "opened"     // 已登记
	CPropagating CStatus = "propagating" // 传播中
	CCompleted  CStatus = "completed"  // 传播完成
)

// RStatus 是传播运行状态。
type RStatus string

const (
	RQueued    RStatus = "queued"    // 排队
	RComputing RStatus = "computing" // 计算中
	RCompleted RStatus = "completed" // 完成
	RAborted   RStatus = "aborted"   // 中止
)

// Level 是影响等级。
type Level string

const (
	LPendingReview       Level = "pending_review"        // 结论待复核（直接支持）
	LConfirmReproduction Level = "confirm_reproduction"  // 复现实验待确认（方法依赖）
	LNotice              Level = "notice"                // 仅提示（背景引用）
)

// IStatus 是影响状态。
type IStatus string

const (
	IOpen     IStatus = "open"     // 未裁决
	IResolved IStatus = "resolved" // 已裁决
)

// Decision 是编辑决定。
type Decision string

const (
	DConfirm Decision = "confirm" // 确认影响成立
	DMiscite Decision = "miscite" // 标记为误连
	DContest Decision = "contest" // 提出争议
)

// NStatus 是通告状态。
type NStatus string

const (
	NComputing         NStatus = "computing"          // 计算中
	NPendingConfirmation NStatus = "pending_confirmation" // 待确认
	NPublished         NStatus = "published"          // 已发布（冻结）
	NSuperseded        NStatus = "superseded"         // 已替代（新版本通告）
)

// DStatus 是争议状态。
type DStatus string

const (
DOpen    DStatus = "open"    // 未决
DResolved DStatus = "resolved" // 已决
)

// Valid 系列方法校验状态机迁移是否合法，非法迁移返回描述性错误。

// CanRegister 判断版本是否可从当前状态登记。
func (s VStatus) CanRegister() bool { return s == VDraft }

// CanCorrect 判断版本是否可发布更正：仅已登记版本。
func (s VStatus) CanCorrect() bool { return s == VRegistered }

// CanWithdraw 判断版本是否可撤回：已登记或已更正。
func (s VStatus) CanWithdraw() bool { return s == VRegistered || s == VCorrected }

// CanBeCited 判断版本是否可作为引用目标：
// 已登记或已更正（更正后内容仍可被引用），已撤回则禁止。
func (s VStatus) CanBeCited() bool { return s == VRegistered || s == VCorrected || s == VWithdrawn }

// CanChallenge 判断断言是否可被更正波及进入受质疑。
func (s AStatus) CanChallenge() bool { return s == AActive }

// CanConfirm 判断断言是否可被确认仍成立。
func (s AStatus) CanConfirm() bool { return s == AChallenged || s == APendingReview }

// CanRevoke 判断断言是否可被撤销。
func (s AStatus) CanRevoke() bool { return s == AChallenged || s == APendingReview }

// ValidRelation 判断引用边分类是否合法。
func ValidRelation(r Relation) bool {
	switch r {
	case RDirectSupport, RMethodDependency, RBackground, RMiscited:
		return true
	}
	return false
}

// String 返回影响等级的展示名。
func (l Level) String() string { return string(l) }

// IsSevere 返回影响是否属于“结论级”而非仅提示。
func (l Level) IsSevere() bool {
	return l == LPendingReview || l == LConfirmReproduction
}

// ErrState 构造状态机迁移错误。
func ErrState(from, to string) error {
	return fmt.Errorf("非法状态迁移: %s -> %s", from, to)
}
