package notice

import (
	"path/filepath"
	"testing"
	"time"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// newBuilderWithSeedCorrection 建立一份已登记文献、断言、更正与一次传播运行，
// 返回 store、builder、更正 ID 与运行 ID 供通告测试复用。
func newBuilderWithSeedCorrection(t *testing.T) (*store.Store, *Builder, int64, int64) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "notice.db"))
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	now := time.Now()
	vid, err := st.InsertVersion(&model.LiteratureVersion{
		LogicalID: "CHEM-7700", Fingerprint: "notice-fp", Title: "notice seed", Discipline: "CHEM",
		Status: model.VRegistered, VersionNo: 1, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.InsertAssertion(&model.Assertion{
		VersionID: vid, ClaimKey: "C1", Text: "root claim", Status: model.AActive, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	corrID, err := st.InsertCorrection(&model.Correction{
		VersionID: vid, Reason: "seed", Status: model.COpened, CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	runID, err := st.InsertRun(&model.PropagationRun{
		CorrectionID: corrID, Status: model.RQueued, CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return st, NewBuilder(st), corrID, runID
}

// TestBuildSupersedesPreviousNotice 验证：同一更正产生新通告时，
// 旧版本被标记为 superseded（快照字节不变），新版本接管为最新且处于待确认。
func TestBuildSupersedesPreviousNotice(t *testing.T) {
	st, b, corrID, runID := newBuilderWithSeedCorrection(t)

	first, err := b.Build(corrID, runID, []string{"CHEM-7700#C1"}, false)
	if err != nil {
		t.Fatalf("构建首版通告失败: %v", err)
	}
	if first.Version != 1 || first.Status != model.NPendingConfirmation {
		t.Fatalf("首版通告状态异常: %+v", first)
	}

	// 发布首版后再次构建：模拟新引用进入下一版影响分析后产生新通告。
	if _, err := b.Publish(first.ID); err != nil {
		t.Fatalf("发布首版通告失败: %v", err)
	}
	firstSnapshot := first.SnapshotJSON

	second, err := b.Build(corrID, runID, []string{"CHEM-7700#C1"}, false)
	if err != nil {
		t.Fatalf("构建新版通告失败: %v", err)
	}
	if second.Version != 2 {
		t.Fatalf("新版通告版本号应为 2: got %d", second.Version)
	}
	if second.Status != model.NPendingConfirmation {
		t.Fatalf("新版通告应处于待确认: got %s", second.Status)
	}

	// 旧版本应被标记为已替代，且快照内容未被改写。
	old, err := st.GetNotice(first.ID)
	if err != nil {
		t.Fatalf("读取旧版通告失败: %v", err)
	}
	if old.Status != model.NSuperseded {
		t.Fatalf("旧版通告应被标记为 superseded: got %s", old.Status)
	}
	if old.SnapshotJSON != firstSnapshot {
		t.Fatalf("旧版通告快照被改写")
	}

	// LatestNotice 现在应指向新版本。
	latest, err := st.LatestNotice(corrID)
	if err != nil || latest == nil {
		t.Fatalf("读取最新通告失败: %v", err)
	}
	if latest.ID != second.ID {
		t.Fatalf("最新通告应为新版: got %d want %d", latest.ID, second.ID)
	}
}

// TestSupersedeNoticeWritesSupersededStatus 直接验证存储层将状态写为
// superseded 而非错误地写为 published。
func TestSupersedeNoticeWritesSupersededStatus(t *testing.T) {
	st, b, corrID, runID := newBuilderWithSeedCorrection(t)
	n, err := b.Build(corrID, runID, nil, false)
	if err != nil {
		t.Fatalf("构建通告失败: %v", err)
	}
	if err := st.SupersedeNotice(n.ID); err != nil {
		t.Fatalf("SupersedeNotice 失败: %v", err)
	}
	got, err := st.GetNotice(n.ID)
	if err != nil || got == nil {
		t.Fatalf("读取通告失败: %v", err)
	}
	if got.Status != model.NSuperseded {
		t.Fatalf("状态应为 superseded: got %s", got.Status)
	}
}
