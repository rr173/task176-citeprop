package service

import (
	"path/filepath"
	"testing"
	"time"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// TestResumeIncompleteRecoversCrashedRun 验证业务不变量：
// 重启必须恢复未完成传播运行。
//
// 模拟进程在传播运行途中崩溃（运行停留在 computing 且无任何影响落库），
// 重开数据库后 ResumeIncomplete 必须能取到该未完成运行、续跑传播，
// 并把运行推进到 completed、产出预期影响。
func TestResumeIncompleteRecoversCrashedRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "resume.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()

	// 建图：root <- direct_support、root <- background 两条入边。
	rootVersionID, err := st.InsertVersion(&model.LiteratureVersion{
		LogicalID: "MED-7001", Fingerprint: "resume-root", Title: "root", Discipline: "MED",
		Status: model.VRegistered, VersionNo: 1, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	targetVersionID, err := st.InsertVersion(&model.LiteratureVersion{
		LogicalID: "MED-7002", Fingerprint: "resume-tgt", Title: "target", Discipline: "MED",
		Status: model.VRegistered, VersionNo: 1, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	rootID, err := st.InsertAssertion(&model.Assertion{VersionID: rootVersionID, ClaimKey: "C1", Text: "r", Status: model.AActive, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	directID, err := st.InsertAssertion(&model.Assertion{VersionID: targetVersionID, ClaimKey: "C1", Text: "d", Status: model.AActive, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	backgroundID, err := st.InsertAssertion(&model.Assertion{VersionID: targetVersionID, ClaimKey: "C2", Text: "b", Status: model.AActive, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.InsertCitation(&model.CitationEdge{SourceAssertion: directID, TargetAssertion: rootID, Relation: model.RDirectSupport, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.InsertCitation(&model.CitationEdge{SourceAssertion: backgroundID, TargetAssertion: rootID, Relation: model.RBackground, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}

	// 发布更正但不走完整 PublishCorrection：直接落一条更正 + 一条
	// “计算中”运行，模拟传播尚未开始就崩溃。
	corrID, err := st.InsertCorrection(&model.Correction{VersionID: rootVersionID, Reason: "crash", Status: model.CPropagating, CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	runID, err := st.InsertRun(&model.PropagationRun{CorrectionID: corrID, Status: model.RComputing, CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	_ = st.UpdateVersionStatus(rootVersionID, model.VCorrected, now)

	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	// 重开数据库，模拟重启恢复。
	st2, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()

	// 前置断言：未完成运行确实被取到（这是 GetIncompleteRuns 修复的点）。
	incomplete, err := st2.GetIncompleteRuns()
	if err != nil {
		t.Fatal(err)
	}
	if len(incomplete) != 1 || incomplete[0].ID != runID || incomplete[0].Status != model.RComputing {
		t.Fatalf("未取到未完成运行: %+v", incomplete)
	}

	svc2 := New(st2)
	n, err := svc2.ResumeIncomplete()
	if err != nil {
		t.Fatalf("ResumeIncomplete 失败: %v", err)
	}
	if n != 1 {
		t.Fatalf("应恢复 1 个运行, got %d", n)
	}

	// 恢复后运行必须完成、影响数量符合图结构（2 条：直接支持 + 背景）。
	restored, err := st2.GetRun(runID)
	if err != nil || restored == nil {
		t.Fatalf("运行丢失: %v", err)
	}
	if restored.Status != model.RCompleted {
		t.Fatalf("运行应已恢复为 completed, got %s", restored.Status)
	}
	impacts, err := st2.GetImpactsByRun(runID)
	if err != nil {
		t.Fatal(err)
	}
	if len(impacts) != 2 {
		t.Fatalf("恢复后影响数量错误: got %d want 2", len(impacts))
	}
}
