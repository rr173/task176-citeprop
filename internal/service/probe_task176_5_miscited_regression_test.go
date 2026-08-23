package service
import (
    "path/filepath"
    "testing"
    "task176-citeprop/internal/model"
    "task176-citeprop/internal/store"
)
func TestBug05MiscitedExcluded(t *testing.T) {
    st,err:=store.Open(filepath.Join(t.TempDir(),"miscited.db")); if err!=nil{t.Fatal(err)}; defer st.Close(); svc:=New(st)
    rv,err:=svc.CreateVersion("CHEM-9905","root","J","chemistry","r");if err!=nil{t.Fatal(err)};if _,err=svc.RegisterVersion(rv.ID);err!=nil{t.Fatal(err)}
    tv,err:=svc.CreateVersion("BIO-9906","target","J","biology","t");if err!=nil{t.Fatal(err)};if _,err=svc.RegisterVersion(tv.ID);err!=nil{t.Fatal(err)}
    root,_:=svc.AddAssertion(rv.ID,"C1","root"); target,_:=svc.AddAssertion(tv.ID,"C1","target")
    edge,err:=svc.AddCitation(target.ID,root.ID,model.RDirectSupport);if err!=nil{t.Fatal(err)}
    if _,err:=svc.Edges.MarkMiscited(edge.ID,"wrong link");err!=nil{t.Fatal(err)}
    result,err:=svc.PublishCorrection(rv.ID,"corrected");if err!=nil{t.Fatal(err)}
    if result.Run.ImpactCount!=0 {t.Fatalf("miscited edge propagated: %+v",result.Run)}
}
