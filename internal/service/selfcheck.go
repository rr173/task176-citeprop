package service

import (
	"fmt"
	"os"
	"path/filepath"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// SelfCheck 是 --smoke-test 的离线自检：完整走一遍业务闭环并
// 关闭重开数据库验证持久化与重启恢复。全部通过返回 nil。
func SelfCheck(dbPath string) error {
	if dbPath == "" {
		dbPath = filepath.Join(os.TempDir(), "citeprop_smoke.db")
	}
	_ = os.Remove(dbPath)

	st, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("打开数据库失败: %w", err)
	}
	svc := New(st)

	// 1. 登记两篇文献并登记版本。
	v1, err := svc.CreateVersion("CHEM-1001", "化合物 X 的合成路线研究", "J.Chem", "chemistry", "digest-a")
	if err != nil {
		return fmt.Errorf("创建文献失败: %w", err)
	}
	if _, err := svc.RegisterVersion(v1.ID); err != nil {
		return fmt.Errorf("登记版本失败: %w", err)
	}
	v2, err := svc.CreateVersion("BIO-2002", "细胞膜通透性实验报告", "Biol.Lett", "biology", "digest-b")
	if err != nil {
		return fmt.Errorf("创建文献失败: %w", err)
	}
	if _, err := svc.RegisterVersion(v2.ID); err != nil {
		return fmt.Errorf("登记版本失败: %w", err)
	}

	// 2. 登记断言。
	a1, err := svc.AddAssertion(v1.ID, "C1", "化合物 X 的产率为 92%")
	if err != nil {
		return fmt.Errorf("添加断言失败: %w", err)
	}
	a2, err := svc.AddAssertion(v2.ID, "C1", "X 处理后的细胞存活率显著提高")
	if err != nil {
		return fmt.Errorf("添加断言失败: %w", err)
	}
	a3, err := svc.AddAssertion(v2.ID, "C2", "该结论支持使用 X 作为培养基添加剂")
	if err != nil {
		return fmt.Errorf("添加断言失败: %w", err)
	}

	// 3. 建立引用边：v2 的两条结论直接支持引用 v1 的断言。
	if _, err := svc.AddCitation(a2.ID, a1.ID, model.RDirectSupport); err != nil {
		return fmt.Errorf("添加引用边失败: %w", err)
	}
	if _, err := svc.AddCitation(a3.ID, a1.ID, model.RBackground); err != nil {
		return fmt.Errorf("添加引用边失败: %w", err)
	}

	// 4. 发布更正，触发影响传播。
	result, err := svc.PublishCorrection(v1.ID, "产率数据更正为 78%")
	if err != nil {
		return fmt.Errorf("发布更正失败: %w", err)
	}
	if result.Run.ImpactCount != 2 {
		return fmt.Errorf("影响数量不符合预期: got %d want 2", result.Run.ImpactCount)
	}
	if result.Notice.Status != model.NPendingConfirmation {
		return fmt.Errorf("通告应处于待确认: got %s", result.Notice.Status)
	}

	// 5. 发布通告（冻结快照）。
	pub, err := svc.Notices.Publish(result.Notice.ID)
	if err != nil {
		return fmt.Errorf("发布通告失败: %w", err)
	}
	if pub.Status != model.NPublished {
		return fmt.Errorf("通告应已发布: got %s", pub.Status)
	}

	// 6. 关闭重开数据库，验证持久化与重启恢复。
	if err := st.Close(); err != nil {
		return err
	}
	st2, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("重开数据库失败: %w", err)
	}
	defer st2.Close()
	svc2 := New(st2)

	corr2, err := st2.GetCorrection(result.Correction.ID)
	if err != nil || corr2 == nil {
		return fmt.Errorf("重启后更正丢失: %v", err)
	}
	notice2, err := st2.GetNotice(result.Notice.ID)
	if err != nil || notice2 == nil {
		return fmt.Errorf("重启后通告丢失: %v", err)
	}
	if notice2.Status != model.NPublished {
		return fmt.Errorf("重启后通告状态错误: %s", notice2.Status)
	}
	impacts, err := st2.GetImpactsByRun(result.Run.RunID)
	if err != nil {
		return fmt.Errorf("重启后影响丢失: %v", err)
	}
	if len(impacts) != 2 {
		return fmt.Errorf("重启后影响数量错误: %d", len(impacts))
	}

	// 7. 追加新引用（发布通告后），验证只进入下一版影响分析。
	a4, err := svc2.AddAssertion(v2.ID, "C3", "后续实验表明 X 影响膜完整性")
	if err != nil {
		return fmt.Errorf("追加断言失败: %w", err)
	}
	if _, err := svc2.AddCitation(a4.ID, a1.ID, model.RMethodDependency); err != nil {
		return fmt.Errorf("追加引用失败: %w", err)
	}
	// 原通告不被改写。
	noticeAfter, err := st2.GetNotice(result.Notice.ID)
	if err != nil || noticeAfter == nil {
		return fmt.Errorf("通告丢失: %v", err)
	}
	if noticeAfter.SnapshotJSON != notice2.SnapshotJSON {
		return fmt.Errorf("已发布通告被改写")
	}

	// 8. 编辑裁决：确认一条影响、为另一条提出争议。
	imp, err := st2.GetImpact(impacts[0].ID)
	if err != nil || imp == nil {
		return fmt.Errorf("影响丢失: %v", err)
	}
	if _, _, err := svc2.Verdicts.Submit(imp.ID, "editor-a", model.DConfirm, "复核通过"); err != nil {
		return fmt.Errorf("提交裁决失败: %w", err)
	}
	if _, _, err := svc2.Verdicts.Submit(imp.ID, "editor-b", model.DContest, "存在分歧"); err != nil {
		return fmt.Errorf("提交争议失败: %w", err)
	}
	open, err := svc2.Verdicts.OpenDisputes()
	if err != nil {
		return fmt.Errorf("查询争议失败: %w", err)
	}
	if len(open) == 0 {
		return fmt.Errorf("应保留争议")
	}

	// 9. 订阅摘要。
	sub, err := svc2.Digests.CreateSubscription("journal@example.com", "chemistry")
	if err != nil {
		return fmt.Errorf("创建订阅失败: %w", err)
	}
	if _, err := svc2.Digests.BuildDigest(sub.ID); err != nil {
		return fmt.Errorf("生成摘要失败: %w", err)
	}

	fmt.Println("selfcheck OK: 持久化、重启恢复、通告冻结、裁决争议、订阅摘要全部通过")
	return nil
}
