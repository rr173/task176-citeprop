package service
import (
    "errors"
    "path/filepath"
    "testing"
    "task176-citeprop/internal/model"
    "task176-citeprop/internal/store"
)
func TestBug04SelfReferenceRejected(t *testing.T) {
    st,err:=store.Open(filepath.Join(t.TempDir(),"self.db")); if err!=nil{t.Fatal(err)}; defer st.Close(); svc:=New(st)
    v,err:=svc.CreateVersion("CHEM-9904","self","J","chemistry","self"); if err!=nil{t.Fatal(err)}; if _,err=svc.RegisterVersion(v.ID);err!=nil{t.Fatal(err)}
    a,err:=svc.AddAssertion(v.ID,"C1","self"); if err!=nil{t.Fatal(err)}
    if _,err:=svc.AddCitation(a.ID,a.ID,model.RDirectSupport); !errors.Is(err,model.ErrSelfReference) { t.Fatalf("self citation error=%v",err) }
}
