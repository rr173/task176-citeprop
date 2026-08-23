package service
import (
    "path/filepath"
    "testing"
    "task176-citeprop/internal/model"
    "task176-citeprop/internal/store"
)
func TestBug10WithdrawnCitationRejected(t *testing.T) {
    st,err:=store.Open(filepath.Join(t.TempDir(),"withdrawn.db"));if err!=nil{t.Fatal(err)};defer st.Close();svc:=New(st)
    src,err:=svc.CreateVersion("CHEM-9915","src","J","chemistry","s");if err!=nil{t.Fatal(err)};if _,err=svc.RegisterVersion(src.ID);err!=nil{t.Fatal(err)}
    dst,err:=svc.CreateVersion("BIO-9916","dst","J","biology","d");if err!=nil{t.Fatal(err)};if _,err=svc.RegisterVersion(dst.ID);err!=nil{t.Fatal(err)}
    source,err:=svc.AddAssertion(src.ID,"C1","source");if err!=nil{t.Fatal(err)};target,err:=svc.AddAssertion(dst.ID,"C1","target");if err!=nil{t.Fatal(err)}
    if _,err=svc.Registry.WithdrawVersion(src.ID);err!=nil{t.Fatal(err)}
    if _,err:=svc.AddCitation(target.ID,source.ID,model.RDirectSupport);err==nil{t.Fatal("withdrawn citation was accepted")}
}
