package service

import (
	"errors"
	"path/filepath"
	"testing"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// TestRejectCitationAndPropagationForWithdrawnSource 验证：来源文献已撤回时
// 拒绝建立引用，且已撤回断言不参与传播。
func TestRejectCitationAndPropagationForWithdrawnSource(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "withdrawn.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := New(st)

	// 被引用的来源版本 v1，将登记后撤回。
	srcV, err := svc.CreateVersion("CHEM-7001", "Source", "J.Src", "chemistry", "src-digest")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RegisterVersion(srcV.ID); err != nil {
		t.Fatal(err)
	}
	srcRoot, err := svc.AddAssertion(srcV.ID, "C1", "被引用的来源断言")
	if err != nil {
		t.Fatal(err)
	}
	// 撤回来源版本。
	if _, err := svc.Registry.WithdrawVersion(srcV.ID); err != nil {
		t.Fatalf("撤回来源版本失败: %v", err)
	}

	// 引用版本 v2 正常登记。
	citeV, err := svc.CreateVersion("BIO-7002", "Citing", "J.Cite", "biology", "cite-digest")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RegisterVersion(citeV.ID); err != nil {
		t.Fatal(err)
	}
	citeA, err := svc.AddAssertion(citeV.ID, "C1", "引用来源的断言")
	if err != nil {
		t.Fatal(err)
	}

	// 1. 建立引用应被拒绝，并返回撤回专用错误 ErrRevokedSource。
	_, err = svc.AddCitation(citeA.ID, srcRoot.ID, model.RDirectSupport)
	if !errors.Is(err, model.ErrRevokedSource) {
		t.Fatalf("撤回来源建立引用应返回 ErrRevokedSource, got %v", err)
	}
	// 方法依赖与背景引用同样应被拒绝。
	if _, err := svc.AddCitation(citeA.ID, srcRoot.ID, model.RMethodDependency); !errors.Is(err, model.ErrRevokedSource) {
		t.Fatalf("方法依赖应返回 ErrRevokedSource, got %v", err)
	}
	if _, err := svc.AddCitation(citeA.ID, srcRoot.ID, model.RBackground); !errors.Is(err, model.ErrRevokedSource) {
		t.Fatalf("背景引用应返回 ErrRevokedSource, got %v", err)
	}
	// 误连边仅记录、不受版本状态限制，应成功。
	if _, err := svc.AddCitation(citeA.ID, srcRoot.ID, model.RMiscited); err != nil {
		t.Fatalf("误连边应不受版本状态限制, got %v", err)
	}
}

// TestWithdrawnAssertionDoesNotPropagate 验证：撤回发生后，已撤回断言不参与传播
// （既不作为受影响源产生，也不作为转发节点）。
func TestWithdrawnAssertionDoesNotPropagate(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "withdrawn-prop.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := New(st)

	// v1：被更正的根文献。
	rootV, err := svc.CreateVersion("CHEM-7101", "Root", "J.Root", "chemistry", "root-digest")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RegisterVersion(rootV.ID); err != nil {
		t.Fatal(err)
	}
	root, err := svc.AddAssertion(rootV.ID, "C1", "root claim")
	if err != nil {
		t.Fatal(err)
	}

	// v2：引用者，正常登记，建立有效引用边。后续将其撤回。
	citeV, err := svc.CreateVersion("BIO-7102", "Citing", "J.Cite", "biology", "cite-digest")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RegisterVersion(citeV.ID); err != nil {
		t.Fatal(err)
	}
	citeA, err := svc.AddAssertion(citeV.ID, "C1", "引用根断言的断言")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddCitation(citeA.ID, root.ID, model.RDirectSupport); err != nil {
		t.Fatal(err)
	}

	// v3：在 v2 撤回前建立指向 citeA 的有效引用，验证传播链。
	chainV, err := svc.CreateVersion("BIO-7103", "Chain", "J.Chain", "biology", "chain-digest")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RegisterVersion(chainV.ID); err != nil {
		t.Fatal(err)
	}
	chainA, err := svc.AddAssertion(chainV.ID, "C1", "链式引用断言")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddCitation(chainA.ID, citeA.ID, model.RDirectSupport); err != nil {
		t.Fatal(err)
	}

	// 撤回中间引用者 v2。撤回后，citeA 所属版本已撤回，
	// 触及 citeA 的传播边应在图构建时被排除。
	if _, err := svc.Registry.WithdrawVersion(citeV.ID); err != nil {
		t.Fatalf("撤回 v2 失败: %v", err)
	}

	// 发布对 v1 的更正，触发传播。
	result, err := svc.PublishCorrection(rootV.ID, "更正根断言")
	if err != nil {
		t.Fatalf("发布更正失败: %v", err)
	}
	// citeA 已撤回，不应作为受影响源产生；chainA 经由已撤回的 citeA 转发的
	// 路径也应不存在。因此期望影响数应为 0（仅剩指向 root 的边，但指向 root
	// 的边其源是 citeA，citeA 已撤回，被排除）。
	if result.Run.ImpactCount != 0 {
		t.Fatalf("已撤回断言不应参与传播, 期望 0 条影响, got %d", result.Run.ImpactCount)
	}
}
