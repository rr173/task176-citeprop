package service
import (
    "path/filepath"
    "testing"
    "task176-citeprop/internal/model"
    "task176-citeprop/internal/store"
)
func TestBug06DisputeRetained(t *testing.T) {
    st,err:=store.Open(filepath.Join(t.TempDir(),"dispute.db"));if err!=nil{t.Fatal(err)};defer st.Close();svc:=New(st)
    rv,err:=svc.CreateVersion("CHEM-9907","root","J","chemistry","r");if err!=nil{t.Fatal(err)};if _,err=svc.RegisterVersion(rv.ID);err!=nil{t.Fatal(err)}
    tv,err:=svc.CreateVersion("BIO-9908","target","J","biology","t");if err!=nil{t.Fatal(err)};if _,err=svc.RegisterVersion(tv.ID);err!=nil{t.Fatal(err)}
    root,_:=svc.AddAssertion(rv.ID,"C1","root");target,_:=svc.AddAssertion(tv.ID,"C1","target");if _,err=svc.AddCitation(target.ID,root.ID,model.RDirectSupport);err!=nil{t.Fatal(err)}
    res,err:=svc.PublishCorrection(rv.ID,"corrected");if err!=nil{t.Fatal(err)}; impacts,_:=st.GetImpactsByRun(res.Run.RunID);if len(impacts)!=1{t.Fatalf("impacts=%d",len(impacts))}
    if _,_,err:=svc.Verdicts.Submit(impacts[0].ID,"editor-a",model.DConfirm,"ok");err!=nil{t.Fatal(err)}
    if _,d,err:=svc.Verdicts.Submit(impacts[0].ID,"editor-b",model.DContest,"disagree");err!=nil||d==nil||d.Status!=model.DOpen{t.Fatalf("dispute=%+v err=%v",d,err)}
}
