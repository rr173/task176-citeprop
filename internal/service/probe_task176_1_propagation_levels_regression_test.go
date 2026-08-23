package service
import (
    "path/filepath"
    "testing"
    "task176-citeprop/internal/model"
    "task176-citeprop/internal/store"
)
func TestBug01PropagationLevels(t *testing.T) {
    st, err := store.Open(filepath.Join(t.TempDir(), "levels.db")); if err != nil { t.Fatal(err) }; defer st.Close()
    svc := New(st)
    rootV, err := svc.CreateVersion("CHEM-9901", "root", "J.Root", "chemistry", "r"); if err != nil { t.Fatal(err) }; if _,err=svc.RegisterVersion(rootV.ID); err!=nil {t.Fatal(err)}
    targetV, err := svc.CreateVersion("BIO-9902", "target", "J.Target", "biology", "t"); if err != nil { t.Fatal(err) }; if _,err=svc.RegisterVersion(targetV.ID); err!=nil {t.Fatal(err)}
    root, _ := svc.AddAssertion(rootV.ID,"C1","root"); direct,_ := svc.AddAssertion(targetV.ID,"C1","direct"); background,_ := svc.AddAssertion(targetV.ID,"C2","background")
    if _,err := svc.AddCitation(direct.ID,root.ID,model.RDirectSupport); err!=nil {t.Fatal(err)}
    if _,err := svc.AddCitation(background.ID,root.ID,model.RBackground); err!=nil {t.Fatal(err)}
    result, err := svc.PublishCorrection(rootV.ID,"correction"); if err!=nil {t.Fatal(err)}
    impacts, err := st.GetImpactsByRun(result.Run.RunID); if err!=nil {t.Fatal(err)}
    got := map[int64]model.Level{}; for _,im := range impacts { got[im.AssertionID]=im.Level }
    if got[direct.ID] != model.LPendingReview || got[background.ID] != model.LNotice { t.Fatalf("levels=%v",got) }
}
