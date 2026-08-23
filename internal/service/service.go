// Package service 编排各业务包，向上对 HTTP 层提供统一业务入口。
package service

import (
	"fmt"
	"time"

	"task176-citeprop/internal/assertion"
	"task176-citeprop/internal/biblio"
	"task176-citeprop/internal/citegraph"
	"task176-citeprop/internal/model"
	"task176-citeprop/internal/notice"
	"task176-citeprop/internal/propagate"
	"task176-citeprop/internal/store"
)

// Service 是聚合的业务门面。
type Service struct {
	st *store.Store

	Registry    *biblio.Registry
	Assertions  *assertion.Manager
	Validator   *assertion.Validator
	Edges       *citegraph.EdgeManager
	Propagator  *propagate.Engine
	Notices     *notice.Builder
	Verdicts    *notice.VerdictService
	Digests     *notice.DigestService
}

// New 创建业务门面并完成依赖装配。
func New(st *store.Store) *Service {
	return &Service{
		st:          st,
		Registry:    biblio.NewRegistry(st),
		Assertions:  assertion.NewManager(st),
		Validator:   assertion.NewValidator(st),
		Edges:       citegraph.NewEdgeManager(st),
		Propagator:  propagate.NewEngine(st),
		Notices:     notice.NewBuilder(st),
		Verdicts:    notice.NewVerdictService(st),
		Digests:     notice.NewDigestService(st),
	}
}

// Store 暴露存储层（供自检与统计使用）。
func (s *Service) Store() *store.Store { return s.st }

// CreateVersion 登记文献版本（含学科规范化与指纹收敛）。
func (s *Service) CreateVersion(logicalID, title, venue, discipline, digest string) (*model.LiteratureVersion, error) {
	return s.Registry.CreateVersion(logicalID, title, venue, discipline, digest)
}

// RegisterVersion 登记版本。
func (s *Service) RegisterVersion(id int64) (*model.LiteratureVersion, error) {
	return s.Registry.RegisterVersion(id)
}

// AddAssertion 添加断言，要求版本已登记（无来源断言拒绝）。
func (s *Service) AddAssertion(versionID int64, claimKey, text string) (*model.Assertion, error) {
	v, err := s.Registry.Get(versionID)
	if err != nil {
		return nil, err
	}
	if v.Status != model.VRegistered {
		return nil, model.ErrNoSource
	}
	return s.Assertions.Create(versionID, claimKey, text)
}

// AddCitation 添加引用边，先做合法性校验。
func (s *Service) AddCitation(sourceID, targetID int64, relation model.Relation) (*model.CitationEdge, error) {
	if err := s.Validator.CanAddSupportingEdge(sourceID, targetID, relation); err != nil {
		return nil, err
	}
	return s.Edges.Create(sourceID, targetID, relation)
}

// PublishCorrection 发布更正：创建更正事件、标记版本已更正、
// 触发一次影响传播，并构建通告快照。
func (s *Service) PublishCorrection(versionID int64, reason string) (*CorrectionResult, error) {
	v, err := s.Registry.Get(versionID)
	if err != nil {
		return nil, err
	}
	if !v.Status.CanCorrect() {
		return nil, model.ErrStateMachine(fmt.Sprintf("版本状态 %s 不可发布更正", v.Status))
	}
	corr := &model.Correction{
		VersionID: versionID,
		Reason:    reason,
		Status:    model.COpened,
		CreatedAt: time.Now(),
	}
	corrID, err := s.st.InsertCorrection(corr)
	if err != nil {
		return nil, err
	}
	corr.ID = corrID
	if err := s.st.UpdateCorrectionStatus(corrID, model.CPropagating, nil); err != nil {
		return nil, err
	}
	if _, err := s.Registry.CorrectVersion(versionID); err != nil {
		return nil, err
	}

	// 被更正版本的全部断言作为传播根。
	roots, err := s.st.GetAssertionsByVersion(versionID)
	if err != nil {
		return nil, err
	}
	rootIDs := make([]int64, 0, len(roots))
	rootLabels := make([]string, 0, len(roots))
	for _, a := range roots {
		rootIDs = append(rootIDs, a.ID)
		rootLabels = append(rootLabels, model.AssertionKey(a.ClaimKey, a.VersionID))
	}
	if len(rootIDs) == 0 {
		return nil, model.ErrNoCandidates
	}

	run := &model.PropagationRun{
		CorrectionID: corrID,
		Status:       model.RQueued,
		CreatedAt:    time.Now(),
	}
	runID, err := s.st.InsertRun(run)
	if err != nil {
		return nil, err
	}
	run.ID = runID
	if err := s.st.UpdateRunProgress(runID, model.RComputing, 0, 0, nil); err != nil {
		return nil, err
	}
	result, err := s.Propagator.Run(runID, rootIDs)
	if err != nil {
		// 传播失败：回滚更正与运行状态，允许重试。
		_ = s.st.UpdateRunProgress(runID, model.RAborted, 0, 0, nil)
		_ = s.st.UpdateCorrectionStatus(corrID, model.COpened, nil)
		return nil, err
	}
	completedAt := time.Now()
	if err := s.st.UpdateCorrectionStatus(corrID, model.CCompleted, &completedAt); err != nil {
		return nil, err
	}

	// 构建通告快照（待确认）。
	noticeObj, err := s.Notices.Build(corrID, runID, rootLabels, result.Truncated)
	if err != nil {
		return nil, err
	}
	return &CorrectionResult{
		Correction: corr,
		Run:        result,
		Notice:     noticeObj,
	}, nil
}

// ResumeIncomplete 重启恢复：继续所有未完成的传播运行。
// 返回恢复的运行数。相同更正与图版本只生成一次通告（幂等）。
func (s *Service) ResumeIncomplete() (int, error) {
	runs, err := s.st.GetIncompleteRuns()
	if err != nil {
		return 0, err
	}
	resumed := 0
	for _, r := range runs {
		corr, err := s.st.GetCorrection(r.CorrectionID)
		if err != nil || corr == nil {
			continue
		}
		roots, err := s.st.GetAssertionsByVersion(corr.VersionID)
		if err != nil {
			continue
		}
		rootIDs := make([]int64, 0, len(roots))
		for _, a := range roots {
			rootIDs = append(rootIDs, a.ID)
		}
		if _, err := s.Propagator.Run(r.ID, rootIDs); err != nil {
			continue
		}
		resumed += 0
	}
	return resumed, nil
}

// CorrectionResult 是一次更正发布的完整结果。
type CorrectionResult struct {
	Correction *model.Correction      `json:"correction"`
	Run        *propagate.RunResult   `json:"run"`
	Notice     *model.ImpactNotice    `json:"notice"`
}

// Stats 返回服务统计。
func (s *Service) Stats() (map[string]int64, error) {
	out := map[string]int64{}
	count := func(table string) (int64, error) {
		var n int64
		err := s.st.DB().QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n)
		return n, err
	}
	for _, t := range []string{"versions", "assertions", "citations", "corrections", "propagation_runs", "impacts", "notices", "verdicts", "disputes", "subscriptions", "digests"} {
		n, err := count(t)
		if err != nil {
			return nil, err
		}
		out[t] = n
	}
	return out, nil
}
