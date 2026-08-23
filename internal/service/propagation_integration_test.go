package service

import (
	"path/filepath"
	"testing"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

func TestPropagationImpactLevelsAndFrozenNotice(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "propagation.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := New(st)

	rootVersion, err := svc.CreateVersion("CHEM-9100", "Root", "J.Root", "chemistry", "root-digest")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RegisterVersion(rootVersion.ID); err != nil {
		t.Fatal(err)
	}
	targetVersion, err := svc.CreateVersion("BIO-9101", "Target", "J.Target", "biology", "target-digest")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RegisterVersion(targetVersion.ID); err != nil {
		t.Fatal(err)
	}
	root, err := svc.AddAssertion(rootVersion.ID, "C1", "root claim")
	if err != nil {
		t.Fatal(err)
	}
	direct, err := svc.AddAssertion(targetVersion.ID, "C1", "direct claim")
	if err != nil {
		t.Fatal(err)
	}
	background, err := svc.AddAssertion(targetVersion.ID, "C2", "background claim")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddCitation(direct.ID, root.ID, model.RDirectSupport); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddCitation(background.ID, root.ID, model.RBackground); err != nil {
		t.Fatal(err)
	}

	result, err := svc.PublishCorrection(rootVersion.ID, "corrected measurement")
	if err != nil {
		t.Fatal(err)
	}
	if result.Run.ImpactCount != 2 || result.Notice.Status != model.NPendingConfirmation {
		t.Fatalf("propagation result=%+v notice=%+v", result.Run, result.Notice)
	}
	if _, err := svc.Notices.Publish(result.Notice.ID); err != nil {
		t.Fatal(err)
	}
	before, err := st.GetNotice(result.Notice.ID)
	if err != nil {
		t.Fatal(err)
	}

	// A later edge belongs to a future analysis and must not rewrite the
	// already published notice snapshot.
	followUp, err := svc.AddAssertion(targetVersion.ID, "C3", "method claim")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddCitation(followUp.ID, root.ID, model.RMethodDependency); err != nil {
		t.Fatal(err)
	}
	after, err := st.GetNotice(result.Notice.ID)
	if err != nil {
		t.Fatal(err)
	}
	if before.SnapshotJSON != after.SnapshotJSON || after.Status != model.NPublished {
		t.Fatalf("published notice changed: before=%s after=%s status=%s", before.SnapshotJSON, after.SnapshotJSON, after.Status)
	}
}

// TestPropagationSkipsMiscitedEdges 验证被编辑标记为误连的引用边不参与传播：
// 一条直接支持边被标记误连后，对应的断言不再出现在影响清单中。
func TestPropagationSkipsMiscitedEdges(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "miscited.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := New(st)

	rootVersion, err := svc.CreateVersion("CHEM-9200", "Root", "J.Root", "chemistry", "root-digest")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RegisterVersion(rootVersion.ID); err != nil {
		t.Fatal(err)
	}
	targetVersion, err := svc.CreateVersion("BIO-9201", "Target", "J.Target", "biology", "target-digest")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RegisterVersion(targetVersion.ID); err != nil {
		t.Fatal(err)
	}
	root, err := svc.AddAssertion(rootVersion.ID, "C1", "root claim")
	if err != nil {
		t.Fatal(err)
	}
	kept, err := svc.AddAssertion(targetVersion.ID, "C1", "kept claim")
	if err != nil {
		t.Fatal(err)
	}
	dropped, err := svc.AddAssertion(targetVersion.ID, "C2", "dropped claim")
	if err != nil {
		t.Fatal(err)
	}
	miscitedEdge, err := svc.AddCitation(dropped.ID, root.ID, model.RDirectSupport)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddCitation(kept.ID, root.ID, model.RDirectSupport); err != nil {
		t.Fatal(err)
	}
	// 发布前把一条直接支持边标记为误连：传播应忽略它。
	if _, err := svc.Edges.MarkMiscited(miscitedEdge.ID, "误连"); err != nil {
		t.Fatal(err)
	}

	result, err := svc.PublishCorrection(rootVersion.ID, "corrected measurement")
	if err != nil {
		t.Fatal(err)
	}
	impacts, err := st.GetImpactsByRun(result.Run.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if result.Run.ImpactCount != 1 || len(impacts) != 1 {
		t.Fatalf("误连边应被忽略: got impact_count=%d impacts=%d", result.Run.ImpactCount, len(impacts))
	}
	if impacts[0].AssertionID != kept.ID {
		t.Fatalf("受影响断言错误: got %d want %d", impacts[0].AssertionID, kept.ID)
	}
}
