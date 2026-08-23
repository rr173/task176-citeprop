package service
import (
    "path/filepath"
    "testing"
    "task176-citeprop/internal/store"
)
func TestBug03DisciplineNormalization(t *testing.T) {
    st,err:=store.Open(filepath.Join(t.TempDir(),"discipline.db")); if err!=nil{t.Fatal(err)}; defer st.Close(); svc:=New(st)
    v,err:=svc.CreateVersion("CHEM-9903","normalized","J","chemistry","digest"); if err!=nil{t.Fatal(err)}
    if v.LogicalID!="CHEM-9903" || v.Discipline!="CHEM" {t.Fatalf("version=%+v",v)}
}
