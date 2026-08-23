package store

import (
	"path/filepath"
	"testing"
	"time"

	"task176-citeprop/internal/model"
)

// openTestDB 打开临时测试数据库。
func openTestDB(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(path)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func testNow() time.Time { return time.Now() }

func TestVersionRoundTrip(t *testing.T) {
	st := openTestDB(t)
	now := testNow()
	v := &model.LiteratureVersion{
		LogicalID:   "CHEM-1",
		Fingerprint: "fp-1",
		Title:       "t",
		Discipline:  "CHEM",
		Status:      model.VDraft,
		VersionNo:   1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	id, err := st.InsertVersion(v)
	if err != nil {
		t.Fatalf("插入版本失败: %v", err)
	}
	got, err := st.GetVersion(id)
	if err != nil || got == nil {
		t.Fatalf("读取版本失败: %v", err)
	}
	if got.Fingerprint != v.Fingerprint {
		t.Errorf("指纹不一致: %s != %s", got.Fingerprint, v.Fingerprint)
	}
	if err := st.UpdateVersionStatus(id, model.VRegistered, now); err != nil {
		t.Fatalf("更新状态失败: %v", err)
	}
	got2, _ := st.GetVersion(id)
	if got2.Status != model.VRegistered {
		t.Errorf("状态未更新: %s", got2.Status)
	}
}

func TestAssertionUniqueClaimKey(t *testing.T) {
	st := openTestDB(t)
	now := testNow()
	vid, err := st.InsertVersion(&model.LiteratureVersion{
		LogicalID: "BIO-2", Fingerprint: "fp-2", Title: "t2", Discipline: "BIO",
		Status: model.VRegistered, VersionNo: 1, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	a := &model.Assertion{VersionID: vid, ClaimKey: "C1", Text: "x", Status: model.AActive, CreatedAt: now, UpdatedAt: now}
	if _, err := st.InsertAssertion(a); err != nil {
		t.Fatalf("插入断言失败: %v", err)
	}
	a2 := &model.Assertion{VersionID: vid, ClaimKey: "C1", Text: "y", Status: model.AActive, CreatedAt: now, UpdatedAt: now}
	if _, err := st.InsertAssertion(a2); err == nil {
		t.Error("重复 claim_key 应报唯一约束错误")
	}
}

func TestPersistAfterReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reopen.db")
	st1, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := testNow()
	vid, err := st1.InsertVersion(&model.LiteratureVersion{
		LogicalID: "PHYS-3", Fingerprint: "fp-3", Title: "t3", Discipline: "PHYS",
		Status: model.VRegistered, VersionNo: 1, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = st1.Close()

	st2, err := Open(path)
	if err != nil {
		t.Fatalf("重开数据库失败: %v", err)
	}
	defer st2.Close()
	got, err := st2.GetVersion(vid)
	if err != nil || got == nil {
		t.Fatalf("重开后版本丢失: %v", err)
	}
	if got.Title != "t3" {
		t.Errorf("重开后标题不一致: %s", got.Title)
	}
}

func TestUpdateRunProgressAndRecovery(t *testing.T) {
	st := openTestDB(t)
	now := testNow()
	vid, err := st.InsertVersion(&model.LiteratureVersion{
		LogicalID: "MED-4", Fingerprint: "fp-4", Title: "t4", Discipline: "MED",
		Status: model.VRegistered, VersionNo: 1, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	cid, err := st.InsertCorrection(&model.Correction{
		VersionID: vid, Reason: "r", Status: model.COpened, CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	rid, err := st.InsertRun(&model.PropagationRun{
		CorrectionID: cid, Status: model.RComputing, CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateRunProgress(rid, model.RComputing, 42, 10, nil); err != nil {
		t.Fatal(err)
	}
	incomplete, err := st.GetIncompleteRuns()
	if err != nil {
		t.Fatal(err)
	}
	if len(incomplete) != 1 || incomplete[0].CursorEdgeID != 42 || incomplete[0].VisitedEdges != 10 {
		t.Errorf("游标未正确持久化: %+v", incomplete)
	}
}
