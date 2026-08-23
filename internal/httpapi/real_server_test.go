package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"task176-citeprop/internal/service"
	"task176-citeprop/internal/store"
)

func TestRealServerHealthAndVersionRoundTrip(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "http.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	ts := httptest.NewServer(NewServer(service.New(st)).Handler())
	defer ts.Close()

	health, err := ts.Client().Get(ts.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer health.Body.Close()
	if health.StatusCode != http.StatusOK {
		t.Fatalf("health status=%d", health.StatusCode)
	}
	var healthBody struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(health.Body).Decode(&healthBody); err != nil {
		t.Fatal(err)
	}
	if healthBody.Status != "ok" {
		t.Fatalf("health body=%+v", healthBody)
	}

	create, err := ts.Client().Post(ts.URL+"/api/versions", "application/json", strings.NewReader(`{"logical_id":"CHEM-9001","title":"HTTP round trip","venue":"J.Test","discipline":"chemistry","digest":"digest-http"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer create.Body.Close()
	if create.StatusCode != http.StatusCreated {
		t.Fatalf("create version status=%d", create.StatusCode)
	}
	var created struct {
		Version struct {
			ID        int64  `json:"id"`
			LogicalID string `json:"logical_id"`
		} `json:"version"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if created.Version.ID == 0 || created.Version.LogicalID != "CHEM-9001" {
		t.Fatalf("created version=%+v", created.Version)
	}

	registered, err := ts.Client().Post(ts.URL+"/api/versions/"+itoa(created.Version.ID)+"/register", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	defer registered.Body.Close()
	if registered.StatusCode != http.StatusOK {
		t.Fatalf("register status=%d", registered.StatusCode)
	}
}

func itoa(v int64) string {
	const digits = "0123456789"
	if v == 0 {
		return "0"
	}
	var out [20]byte
	i := len(out)
	for v > 0 {
		i--
		out[i] = digits[v%10]
		v /= 10
	}
	return string(out[i:])
}
