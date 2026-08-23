package model

import (
	"errors"
	"fmt"
)

// DomainErrorKind 区分领域错误的类别，便于 HTTP 层映射状态码。
type DomainErrorKind string

const (
	KindNotFound    DomainErrorKind = "not_found"
	KindConflict    DomainErrorKind = "conflict"
	KindInvalid     DomainErrorKind = "invalid"
	KindState       DomainErrorKind = "state"
	KindConcurrency DomainErrorKind = "concurrency"
)

// DomainError 是统一的领域错误类型。
type DomainError struct {
	Kind    DomainErrorKind `json:"kind"`
	Message string          `json:"message"`
}

func (e *DomainError) Error() string { return e.Message }

// 常用领域错误构造器。

func ErrNotFound(what string) *DomainError {
	return &DomainError{Kind: KindNotFound, Message: fmt.Sprintf("未找到: %s", what)}
}

func ErrConflict(msg string) *DomainError {
	return &DomainError{Kind: KindConflict, Message: msg}
}

func ErrInvalid(msg string) *DomainError {
	return &DomainError{Kind: KindInvalid, Message: msg}
}

func ErrStateMachine(msg string) *DomainError {
	return &DomainError{Kind: KindState, Message: msg}
}

func ErrConcurrency(msg string) *DomainError {
	return &DomainError{Kind: KindConcurrency, Message: msg}
}

// 预置错误常量。
var (
	ErrEmptyTitle      = ErrInvalid("文献标题不能为空")
	ErrEmptyLogicalID  = ErrInvalid("文献逻辑标识不能为空")
	ErrEmptyClaimText  = ErrInvalid("断言文本不能为空")
	ErrEmptyClaimKey   = ErrInvalid("断言键不能为空")
	ErrNoSource        = ErrInvalid("断言必须挂载到已登记版本")
	ErrSameVersionEdge = ErrInvalid("引用边不能指向同一文献版本内的断言")
	ErrCrossDiscipline = ErrConflict("跨学科标识冲突：逻辑标识前缀与学科不符")
	ErrSelfReference   = ErrInvalid("不允许自引用环：源断言与目标断言相同")
	ErrRevokedSource   = ErrStateMachine("已撤回版本禁止新增支持边")
	ErrUnregistered    = ErrStateMachine("仅已登记版本可被引用")
	ErrDuplicateClaim  = ErrConflict("同版本内断言键重复")
	ErrDuplicateEdge   = ErrConflict("同源同目标的引用边已存在")
	ErrNoCandidates    = ErrNotFound("该更正没有可传播的断言")
)

// AsDomain 将任意错误归一为 DomainError；未知错误归类为 Invalid。
func AsDomain(err error) *DomainError {
	if err == nil {
		return nil
	}
	var de *DomainError
	if errors.As(err, &de) {
		return de
	}
	return &DomainError{Kind: KindInvalid, Message: err.Error()}
}

// HTTPStatus 返回领域错误对应的 HTTP 状态码。
func (e *DomainError) HTTPStatus() int {
	switch e.Kind {
	case KindNotFound:
		return 404
	case KindConflict:
		return 409
	case KindState:
		return 422
	case KindConcurrency:
		return 409
	default:
		return 400
	}
}
