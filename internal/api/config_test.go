package api

import (
	"path/filepath"
	"testing"

	"fastanalytics/internal/auth"
	"fastanalytics/internal/store/meta"
)

func TestPublicConfigExposesRetention(t *testing.T) {
	m, err := meta.Open(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	svc := &auth.Service{Meta: m, Registration: "closed"}
	e := &env{t: t, meta: m, svc: svc}
	e.h = NewRouter(Deps{Meta: m, Auth: svc, BaseURL: "http://localhost:8080", RetentionMonths: 60})

	r := e.do("GET", "/api/config", "", nil) // no session: the public dashboard needs it too
	if r.Code != 200 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if got := r.json()["retention_months"]; got != float64(60) {
		t.Fatalf("retention_months = %v", got)
	}
}
