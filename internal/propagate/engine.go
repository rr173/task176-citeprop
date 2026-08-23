package propagate

import (
	"fmt"
	"time"

	"task176-citeprop/internal/citegraph"
	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// Engine 是影响传播引擎。它从被更正断言出发沿引用图反向遍历：
// 被更正断言 X 被断言 Y 引用（Y→X），则 Y 受影响；Y 又可能被
// Z 引用（Z→Y），Z 也随之受影响，以此类推。
//
// 传播语义：
//   - 影响等级由每条引用边的分类决定，多路径取最严重等级；
//   - 环通过“已访问边集”截断并显式说明；
//   - 相同更正与图版本只生成一次影响（UNIQUE(run_id, assertion_id)）；
//   - 运行进度以游标持久化，重启后可续跑。
type Engine struct {
	st *store.Store
}

// NewEngine 创建传播引擎。
func NewEngine(st *store.Store) *Engine { return &Engine{st: st} }

// Run 执行一次传播运行。rootIDs 是被更正版本下全部断言的 ID。
// 若 run 已存在未完成状态（重启恢复），从已产生的影响继续。
func (e *Engine) Run(runID int64, rootIDs []int64) (*RunResult, error) {
	if len(rootIDs) == 0 {
		return nil, model.ErrNoCandidates
	}
	run, err := e.st.GetRun(runID)
	if err != nil {
		return nil, err
	}
	if run == nil {
		return nil, model.ErrNotFound("传播运行")
	}
	g, err := citegraph.Load(e.st)
	if err != nil {
		return nil, err
	}
	// 回填断言标签，供路径证据展示。
	if err := e.labelGraph(g); err != nil {
		return nil, err
	}

	detector := citegraph.NewCycleDetector()
	seeds := map[int64]bool{}
	for _, r := range rootIDs {
		// 过滤掉已撤回断言：已撤回断言不作为传播根参与传播。
		withdrawn, err := e.assertionWithdrawn(r)
		if err != nil {
			return nil, err
		}
		if withdrawn {
			continue
		}
		seeds[r] = true
	}
	if len(seeds) == 0 {
		// 全部根断言均已撤回：无可传播断言。
		return nil, model.ErrNoCandidates
	}

	// 若为重跑，把已有影响的断言作为种子（幂等续跑）。
	existing, err := e.st.GetImpactsByRun(runID)
	if err != nil {
		return nil, err
	}
	affected := map[int64]*model.Impact{}
	for _, im := range existing {
		affected[im.AssertionID] = im
	}

	queue := newWorkQueue()
	visitedEdges := run.VisitedEdges
	for seed := range seeds {
		queue.push(seed, seed, nil)
	}

	now := time.Now()
	for !queue.empty() {
		w, ok := queue.pop()
		if !ok {
			break
		}
		edges := g.Incoming(w.assertionID)
		for _, edge := range edges {
			if !detector.Visit(edge.ID) {
				continue // 环：该边已被访问，截断
			}
			visitedEdges++
			level := LevelFor(edge.Relation)
			if level == "" {
				continue
			}
			srcID := edge.SourceAssertion
			// 纵深防御：图构建已排除触及已撤回断言的边，此处再确认
			// 受影响源断言本身未撤回，避免与图快照存在时间差时复活撤回断言。
			withdrawn, err := e.assertionWithdrawn(srcID)
			if err != nil {
				return nil, err
			}
			if withdrawn {
				continue
			}
			path := append(append([]model.PathEdge{}, w.path...), model.PathEdge{Seq: int64(len(w.path)) + 1, EdgeID: edge.ID})
			proof := e.buildProof(g, w.rootID, srcID, path, level, detector.Truncated())
			fp := proof.Fingerprint()

			if existingImpact, ok := affected[srcID]; ok {
				// 已存在影响：保留更严重的等级。
				if Severity(level) > Severity(existingImpact.Level) {
					existingImpact.Level = level
					existingImpact.PathFinger = fp
					existingImpact.UpdatedAt = now
					if err := e.st.UpdateImpactLevel(existingImpact.ID, level, fp, now); err != nil {
						return nil, err
					}
				}
				continue
			}
			im := &model.Impact{
				RunID:       runID,
				AssertionID: srcID,
				Level:       level,
				PathFinger:  fp,
				Status:      model.IOpen,
				CreatedAt:   now,
				UpdatedAt:   now,
			}
			id, err := e.st.InsertImpact(im)
			if err != nil {
				// 并发或重复：重新读取既有影响并比较等级。
				dup, _ := e.st.GetImpactByRunAndAssertion(runID, srcID)
				if dup != nil {
					affected[srcID] = dup
					continue
				}
				return nil, err
			}
			im.ID = id
			affected[srcID] = im
			if err := e.st.InsertPathEdges(id, path); err != nil {
				return nil, err
			}
			// 每处理一条边更新一次游标（续跑断点）。
			if visitedEdges%10 == 0 {
				if err := e.st.UpdateRunProgress(runID, model.RComputing, edge.ID, visitedEdges, nil); err != nil {
					return nil, err
				}
			}
			queue.push(srcID, w.rootID, path)
		}
	}

	// 标记完成。
	completedAt := time.Now()
	if err := e.st.UpdateRunProgress(runID, model.RCompleted, 0, visitedEdges, &completedAt); err != nil {
		return nil, err
	}
	return &RunResult{
		RunID:        runID,
		ImpactCount:  len(affected),
		VisitedEdges: visitedEdges,
		CycleCount:   detector.CycleCount(),
		Truncated:    detector.Truncated(),
	}, nil
}

// buildProof 构造一条影响的可审计路径证据：从被更正断言（root）
// 到受影响断言（srcID）的引用边序列。
func (e *Engine) buildProof(g *citegraph.Graph, rootID, srcID int64, path []model.PathEdge, level model.Level, truncated bool) *model.ImpactProof {
	p := &model.ImpactProof{
		RootAssertion:   g.Label(rootID),
		TargetAssertion: g.Label(srcID),
		Level:           level,
		CycleTruncated:  truncated,
	}
	for _, pe := range path {
		e2, err := e.st.GetCitation(pe.EdgeID)
		if err != nil || e2 == nil {
			continue
		}
		p.Edges = append(p.Edges, model.ProofEdge{
			EdgeID:   e2.ID,
			Relation: string(e2.Relation),
			From:     g.Label(e2.SourceAssertion),
			To:       g.Label(e2.TargetAssertion),
		})
	}
	return p
}

// labelGraph 为图中的断言回填展示标签。
func (e *Engine) labelGraph(g *citegraph.Graph) error {
	for _, id := range g.AssertionIDs() {
		a, err := e.st.GetAssertion(id)
		if err != nil {
			return err
		}
		if a == nil {
			continue
		}
		g.SetLabel(id, model.AssertionKey(a.ClaimKey, a.VersionID))
	}
	return nil
}

// assertionWithdrawn 判断断言所属文献版本是否已撤回。
// 已撤回断言不参与传播。
func (e *Engine) assertionWithdrawn(assertionID int64) (bool, error) {
	a, err := e.st.GetAssertion(assertionID)
	if err != nil {
		return false, err
	}
	if a == nil {
		return false, nil
	}
	v, err := e.st.GetVersion(a.VersionID)
	if err != nil {
		return false, err
	}
	if v == nil {
		return false, nil
	}
	return v.Status == model.VWithdrawn, nil
}

// RunResult 是一次传播运行的摘要结果。
type RunResult struct {
	RunID        int64 `json:"run_id"`
	ImpactCount  int   `json:"impact_count"`
	VisitedEdges int   `json:"visited_edges"`
	CycleCount   int   `json:"cycle_count"`
	Truncated    bool  `json:"truncated"`
}

func (r *RunResult) String() string {
	return fmt.Sprintf("run#%d 影响=%d 边=%d 环截断=%d", r.RunID, r.ImpactCount, r.VisitedEdges, r.CycleCount)
}
