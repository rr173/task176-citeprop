package service
import (
    "path/filepath"
    "testing"
    "task176-citeprop/internal/model"
    "task176-citeprop/internal/store"
)
func TestBug07NoticeVersionsSupersede(t *testing.T) {
    st,err:=store.Open(filepath.Join(t.TempDir(),"notice.db"));if err!=nil{t.Fatal(err)};defer st.Close();svc:=New(st)
    rv,err:=svc.CreateVersion("CHEM-9909","root","J","chemistry","r");if err!=nil{t.Fatal(err)};if _,err=svc.RegisterVersion(rv.ID);err!=nil{t.Fatal(err)}
    tv,err:=svc.CreateVersion("BIO-9910","target","J","biology","t");if err!=nil{t.Fatal(err)};if _,err=svc.RegisterVersion(tv.ID);err!=nil{t.Fatal(err)}
    root,_:=svc.AddAssertion(rv.ID,"C1","root");target,_:=svc.AddAssertion(tv.ID,"C1","target");if _,err=svc.AddCitation(target.ID,root.ID,model.RDirectSupport);err!=nil{t.Fatal(err)}
    res,err:=svc.PublishCorrection(rv.ID,"corrected");if err!=nil{t.Fatal(err)};if _,err=svc.Notices.Publish(res.Notice.ID);err!=nil{t.Fatal(err)}
    second,err:=svc.Notices.Build(res.Correction.ID,res.Run.RunID,[]string{"C1@v1"},false);if err!=nil{t.Fatal(err)}
    old,_:=st.GetNotice(res.Notice.ID)
    if old.Status!=model.NSuperseded || second.Version!=2 {t.Fatalf("old=%+v second=%+v",old,second)}
}
