package propagate

import "task176-citeprop/internal/model"

// PruneOptions 控制影响证明的裁剪策略。
type PruneOptions struct {
	// KeepBackground 为 true 时保留背景引用边；为 false 时背景边
	// 只影响等级提示，不进入证据链（“可裁剪的影响证明”）。
	KeepBackground bool
	// MaxHops 限制证据链最大跳数；超过的部分省略并标记 Pruned。
	MaxHops int
}

// PruneProof 按裁剪策略裁剪影响证明：
//   - 省略背景边（默认）以聚焦结论级证据；
//   - 超过 MaxHops 的尾部边被省略，并标记 Pruned=true，
//     读者明确知道证明被裁剪过，不会误认为是完整路径。
//
// 裁剪不会改变路径指纹的原始语义——指纹在裁剪前计算，
// 因此同一影响在不同裁剪策略下共享原始指纹，可交叉核验。
func PruneProof(p *model.ImpactProof, opt PruneOptions) *model.ImpactProof {
	if p == nil {
		return nil
	}
	out := *p
	kept := make([]model.ProofEdge, 0, len(p.Edges))
	for _, e := range p.Edges {
		if e.Relation == string(model.RBackground) && !opt.KeepBackground {
			continue
		}
		kept = append(kept, e)
	}
	if opt.MaxHops > 0 && len(kept) > opt.MaxHops {
		kept = kept[:opt.MaxHops]
		out.Pruned = true
	}
	if len(kept) != len(p.Edges) {
		out.Pruned = true
	}
	out.Edges = kept
	return &out
}

// DefaultPrune 返回默认裁剪选项：去掉背景边，最长保留 6 跳。
func DefaultPrune() PruneOptions {
	return PruneOptions{KeepBackground: false, MaxHops: 6}
}
