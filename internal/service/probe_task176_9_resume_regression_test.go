package service
import (
    "path/filepath"
    "testing"
    "time"
    "task176-citeprop/internal/model"
    "task176-citeprop/internal/store"
)
func TestBug09ResumeIncomplete(t *testing.T) {
    st,err:=store.Open(filepath.Join(t.TempDir(),"resume.db"));if err!=nil{t.Fatal(err)};defer st.Close();svc:=New(st)
    v,err:=svc.CreateVersion("CHEM-9914","root","J","chemistry","resume");if err!=nil{t.Fatal(err)};if _,err=svc.RegisterVersion(v.ID);err!=nil{t.Fatal(err)}
    a,err:=svc.AddAssertion(v.ID,"C1","root");if err!=nil{t.Fatal(err)}
    cID,err:=st.InsertCorrection(&model.Correction{VersionID:v.ID,Reason:"resume",Status:model.CPropagating,CreatedAt:time.Now()});if err!=nil{t.Fatal(err)}
    runID,err:=st.InsertRun(&model.PropagationRun{CorrectionID:cID,Status:model.RComputing,CreatedAt:time.Now()});if err!=nil{t.Fatal(err)}
    _=a; _=runID
    resumed,err:=svc.ResumeIncomplete();if err!=nil{t.Fatal(err)};if resumed!=1{t.Fatalf("resumed=%d",resumed)}
}
