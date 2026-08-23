package httpapi
import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "path/filepath"
    "strconv"
    "strings"
    "testing"
    "task176-citeprop/internal/service"
    "task176-citeprop/internal/store"
)
func TestBug08VersionPagination(t *testing.T) {
    st,err:=store.Open(filepath.Join(t.TempDir(),"page.db"));if err!=nil{t.Fatal(err)};defer st.Close();svc:=service.New(st)
    for i:=0;i<3;i++{if _,err:=svc.CreateVersion("CHEM-"+strconv.Itoa(9911+i),"v","J","chemistry","d"+strconv.Itoa(i));err!=nil{t.Fatal(err)}}
    ts:=httptest.NewServer(NewServer(svc).Handler());defer ts.Close()
    resp,err:=http.Get(ts.URL+"/api/versions?limit=2&offset=0");if err!=nil{t.Fatal(err)};defer resp.Body.Close();if resp.StatusCode!=http.StatusOK{t.Fatalf("status=%d",resp.StatusCode)}
    var body struct{Items []any `json:"items"`};if err:=json.NewDecoder(resp.Body).Decode(&body);err!=nil{t.Fatal(err)};if len(body.Items)!=2{t.Fatalf("items=%d",len(body.Items))}
    _=strings.Builder{}
}
