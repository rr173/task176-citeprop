// Package propagate 实现影响传播引擎：从被更正断言出发，
// 沿引用图按关系规则计算受影响断言与可审计路径证据。
package propagate

import (
	"task176-citeprop/internal/model"
)

// Rule 描述一种引用关系对应的传播等级。
type Rule struct {
	Relation model.Relation
	Level    model.Level
}

// Rules 是传播等级规则表：
//
//	direct_support     → 结论待复核
//	method_dependency  → 复现实验待确认
//	background         → 仅提示
//
// miscited 边不参与传播（引擎构建图时已排除）。
var Rules = []Rule{
	{Relation: model.RDirectSupport, Level: model.LPendingReview},
	{Relation: model.RMethodDependency, Level: model.LConfirmReproduction},
	{Relation: model.RBackground, Level: model.LNotice},
}

// LevelFor 返回某引用关系对应的影响等级。
// 未知关系返回空等级（调用方应已校验）。
func LevelFor(r model.Relation) model.Level {
	for _, rule := range Rules {
		if rule.Relation == r {
			return rule.Level
		}
	}
	return ""
}

// MergeLevel 合并两个等级，返回更严重者。
// 严重度排序：pending_review > confirm_reproduction > notice。
func MergeLevel(a, b model.Level) model.Level {
	if Severity(a) >= Severity(b) {
		return a
	}
	return b
}

// Severity 返回等级的严重度分值。
func Severity(l model.Level) int {
	switch l {
	case model.LPendingReview:
		return 3
	case model.LConfirmReproduction:
		return 2
	case model.LNotice:
		return 1
	}
	return 0
}

// ClassifyNote 为编辑提示生成人读说明。
func ClassifyNote(l model.Level) string {
	switch l {
	case model.LPendingReview:
		return "结论待复核：被更正断言直接支持该结论"
	case model.LConfirmReproduction:
		return "复现实验待确认：被更正断言被该方法依赖"
	case model.LNotice:
		return "仅提示：被更正断言仅作为背景引用"
	}
	return "未知影响等级"
}
