package service

import (
	"errors"
	"path/filepath"
	"testing"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// setupRegisteredVersionAndAssertions 建立一个已登记版本及其下两条断言，
// 用于自引用与同版本引用测试。
func setupRegisteredVersionAndAssertions(t *testing.T, svc *Service, logicalID, discipline string) (a1, a2 *model.Assertion) {
	t.Helper()
	v, err := svc.CreateVersion(logicalID, "self-ref title", "J.Test", discipline, logicalID+"-digest")
	if err != nil {
		t.Fatalf("创建文献失败: %v", err)
	}
	if _, err := svc.RegisterVersion(v.ID); err != nil {
		t.Fatalf("登记版本失败: %v", err)
	}
	a1, err = svc.AddAssertion(v.ID, "C1", "断言一")
	if err != nil {
		t.Fatalf("添加断言失败: %v", err)
	}
	a2, err = svc.AddAssertion(v.ID, "C2", "断言二")
	if err != nil {
		t.Fatalf("添加断言失败: %v", err)
	}
	return a1, a2
}

// TestAddCitationRejectsSelfReference 验证源断言与目标断言相同（自引用环）被拒绝。
func TestAddCitationRejectsSelfReference(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "selfref.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := New(st)

	a1, _ := setupRegisteredVersionAndAssertions(t, svc, "CHEM-7001", "chemistry")

	if _, err := svc.AddCitation(a1.ID, a1.ID, model.RDirectSupport); !errors.Is(err, model.ErrSelfReference) {
		t.Fatalf("同断言自引用应返回 ErrSelfReference, got %v", err)
	}
	// 误连关系同样拒绝自引用。
	if _, err := svc.AddCitation(a1.ID, a1.ID, model.RMiscited); !errors.Is(err, model.ErrSelfReference) {
		t.Fatalf("同断言自引用(误连)应返回 ErrSelfReference, got %v", err)
	}
	// 校验拦截后不应落库。
	if n, err := st.CountCitationsByTarget(a1.ID); err != nil || n != 0 {
		t.Fatalf("自引用边不应入库, got n=%d err=%v", n, err)
	}
}

// TestAddCitationRejectsSameVersion 验证源与目标属于同一文献版本被拒绝。
func TestAddCitationRejectsSameVersion(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "samever.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := New(st)

	a1, a2 := setupRegisteredVersionAndAssertions(t, svc, "BIO-7002", "biology")

	for _, rel := range []model.Relation{model.RDirectSupport, model.RMethodDependency, model.RBackground, model.RMiscited} {
		if _, err := svc.AddCitation(a1.ID, a2.ID, rel); !errors.Is(err, model.ErrSameVersionEdge) {
			t.Fatalf("同版本引用(%s)应返回 ErrSameVersionEdge, got %v", rel, err)
		}
	}
	if n, err := st.CountCitationsByTarget(a2.ID); err != nil || n != 0 {
		t.Fatalf("同版本边不应入库, got n=%d err=%v", n, err)
	}
}

// TestAddCitationAcceptsCrossVersion 验证跨版本引用仍可正常建立。
func TestAddCitationAcceptsCrossVersion(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "crossver.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := New(st)

	a1, _ := setupRegisteredVersionAndAssertions(t, svc, "MATH-7003", "mathematics")
	// 第二篇文献，跨版本引用 a1。
	v2, err := svc.CreateVersion("CS-7004", "other", "J.Other", "cs", "cs-digest")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RegisterVersion(v2.ID); err != nil {
		t.Fatal(err)
	}
	aOther, err := svc.AddAssertion(v2.ID, "C1", "外部断言")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddCitation(aOther.ID, a1.ID, model.RDirectSupport); err != nil {
		t.Fatalf("跨版本引用应成功, got %v", err)
	}
}
