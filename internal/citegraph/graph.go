// Package citegraph 构建引用有向图并提供遍历能力。
// 节点为断言，边为引用边（分类：直接支持/方法依赖/背景/误连）。
package citegraph

import (
	"strconv"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// Graph 是从存储层构建的引用图快照，供传播引擎只读遍历。
// 构建时排除已误连的边，保证传播只沿有效引用进行。
type Graph struct {
	// incoming[assertionID] = 指向该断言的入边（未误连）。
	incoming map[int64][]*model.CitationEdge
	// labels[assertionID] = 断言的展示键（claimKey@versionID）。
	labels map[int64]string
}

// Load 从存储层加载全部未误连引用边与断言标签。
//
// 构建时排除两类无效边：误连边（Miscited）以及触及已撤回断言的边
// （源或目标断言所属版本已撤回）。已撤回断言不参与传播：既不作为入边
// 目标转发影响，也不作为受影响源被产生。
func Load(st *store.Store) (*Graph, error) {
	g := &Graph{
		incoming: map[int64][]*model.CitationEdge{},
		labels:   map[int64]string{},
	}
	edges, err := st.ListCitations(0, 1<<20, 0)
	if err != nil {
		return nil, err
	}
	// 缓存断言与版本状态，避免对同一断言/版本重复查询。
	assertionCache := map[int64]*model.Assertion{}
	versionStatusCache := map[int64]model.VStatus{}
	assertionWithdrawn := func(id int64) (bool, error) {
		a, ok := assertionCache[id]
		if !ok {
			a, err = st.GetAssertion(id)
			if err != nil {
				return false, err
			}
			assertionCache[id] = a
		}
		if a == nil {
			return false, nil
		}
		status, ok := versionStatusCache[a.VersionID]
		if !ok {
			v, err := st.GetVersion(a.VersionID)
			if err != nil {
				return false, err
			}
			if v == nil {
				return false, nil
			}
			status = v.Status
			versionStatusCache[a.VersionID] = status
		}
		return status == model.VWithdrawn, nil
	}
	for _, e := range edges {
		if e.Miscited {
			continue
		}
		srcWithdrawn, err := assertionWithdrawn(e.SourceAssertion)
		if err != nil {
			return nil, err
		}
		if srcWithdrawn {
			continue
		}
		tgtWithdrawn, err := assertionWithdrawn(e.TargetAssertion)
		if err != nil {
			return nil, err
		}
		if tgtWithdrawn {
			continue
		}
		g.incoming[e.TargetAssertion] = append(g.incoming[e.TargetAssertion], e)
	}
	// 断言标签通过 service 层回填，此处仅建立空映射占位。
	return g, nil
}

// SetLabel 注册断言的展示键。
func (g *Graph) SetLabel(assertionID int64, label string) { g.labels[assertionID] = label }

// Label 返回断言的展示键；未知断言返回占位符。
func (g *Graph) Label(assertionID int64) string {
	if l, ok := g.labels[assertionID]; ok {
		return l
	}
	return "a#" + strconv.FormatInt(assertionID, 10)
}

// Incoming 返回指向某断言的全部有效入边。
func (g *Graph) Incoming(assertionID int64) []*model.CitationEdge {
	return g.incoming[assertionID]
}

// HasIncoming 判断断言是否被任何有效引用指向。
func (g *Graph) HasIncoming(assertionID int64) bool {
	return len(g.incoming[assertionID]) > 0
}

// EdgeCount 返回图中的有效引用边总数。
func (g *Graph) EdgeCount() int {
	n := 0
	for _, es := range g.incoming {
		n += len(es)
	}
	return n
}

// AssertionIDs 返回图中出现的全部断言 ID 集合（源与目标）。
func (g *Graph) AssertionIDs() []int64 {
	seen := map[int64]bool{}
	for _, es := range g.incoming {
		for _, ed := range es {
			seen[ed.SourceAssertion] = true
			seen[ed.TargetAssertion] = true
		}
	}
	out := make([]int64, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	return out
}
