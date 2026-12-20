package api

import (
	"context"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"fastanalytics/internal/auth"
	"fastanalytics/internal/store/meta"
)

type fakeHits struct {
	mu      sync.Mutex
	deleted []uint32
}

func (f *fakeHits) DeleteSite(_ context.Context, id uint32) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted = append(f.deleted, id)
	return nil
}

// newSitesEnv is newEnv plus a fake hits store and a change counter.
func newSitesEnv(t *testing.T) (*env, *fakeHits, *int) {
	t.Helper()
	m, err := meta.Open(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	svc := &auth.Service{Meta: m, Registration: "invite"}
	fh := &fakeHits{}
	changed := new(int)
	e := &env{t: t, meta: m, svc: svc}
	e.h = NewRouter(Deps{Meta: m, Auth: svc, BaseURL: "http://localhost:8080", Hits: fh, OnSitesChanged: func() { *changed++ }})
	return e, fh, changed
}

func siteID(r resp) string { return strconv.Itoa(int(r.json()["id"].(float64))) }

func TestCreateListGetPatchSite(t *testing.T) {
	e, _, changed := newSitesEnv(t)
	c := e.admin()
	r := e.do("POST", "/api/sites", `{"domain":"WWW.Example.com","timezone":"Europe/Paris"}`, csrf, c)
	if r.Code != 201 || r.json()["domain"] != "example.com" || r.json()["timezone"] != "Europe/Paris" || *changed != 1 {
		t.Fatalf("%d %s changed=%d", r.Code, r.Body, *changed)
	}
	id := siteID(r)
	if g := e.do("GET", "/api/sites/"+id, "", nil, c); g.Code != 200 || g.json()["domain"] != "example.com" {
		t.Fatalf("%d %s", g.Code, g.Body)
	}
	if l := e.do("GET", "/api/sites", "", nil, c); l.Code != 200 || l.Body.String() == "[]\n" {
		t.Fatalf("%d %s", l.Code, l.Body)
	}
	p := e.do("PATCH", "/api/sites/"+id, `{"timezone":"Asia/Tokyo"}`, csrf, c)
	if p.Code != 200 || p.json()["timezone"] != "Asia/Tokyo" || p.json()["domain"] != "example.com" || *changed != 2 {
		t.Fatalf("%d %s", p.Code, p.Body)
	}
}

func TestCreateSiteDefaultsToUTC(t *testing.T) {
	e, _, _ := newSitesEnv(t)
	c := e.admin()
	if r := e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c); r.Code != 201 || r.json()["timezone"] != "UTC" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
}

func TestCreateSiteInvalidInput400(t *testing.T) {
	e, _, _ := newSitesEnv(t)
	c := e.admin()
	for _, body := range []string{
		`{"domain":"a.com","timezone":"Mars/Base"}`, `{"domain":""}`, `{"domain":"https://a.com"}`,
		`{"domain":"a.com/path"}`, `{"domain":"a b.com"}`, `{"domain":"-a.com"}`, `{"domain":"a..com"}`,
	} {
		if r := e.do("POST", "/api/sites", body, csrf, c); r.Code != 400 {
			t.Fatalf("%s -> %d", body, r.Code)
		}
	}
}

func TestCreateSiteDuplicateDomain409(t *testing.T) {
	e, _, _ := newSitesEnv(t)
	c := e.admin()
	e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c)
	if r := e.do("POST", "/api/sites", `{"domain":"www.a.com"}`, csrf, c); r.Code != 409 {
		t.Fatalf("%d", r.Code)
	}
}

func TestSitesRequireAuth(t *testing.T) {
	e, _, _ := newSitesEnv(t)
	if r := e.do("GET", "/api/sites", "", nil); r.Code != 401 {
		t.Fatalf("%d", r.Code)
	}
}

func TestOtherAccountGets404OnGetPatchDeleteShare(t *testing.T) {
	e, fh, _ := newSitesEnv(t)
	adm := e.admin()
	owner, _ := e.user("owner@x.org")
	other, _ := e.user("other@x.org")
	r := e.do("POST", "/api/sites", `{"domain":"mine.com"}`, csrf, owner)
	id := siteID(r)
	for _, c := range [][3]string{
		{"GET", "/api/sites/" + id, ""}, {"PATCH", "/api/sites/" + id, `{"timezone":"UTC"}`},
		{"DELETE", "/api/sites/" + id, ""}, {"POST", "/api/sites/" + id + "/share", ""}, {"DELETE", "/api/sites/" + id + "/share", ""},
	} {
		if r := e.do(c[0], c[1], c[2], csrf, other); r.Code != 404 {
			t.Fatalf("%s %s as other: %d", c[0], c[1], r.Code)
		}
	}
	if len(fh.deleted) != 0 {
		t.Fatal("hits deleted by a non-owner")
	}
	if l := e.do("GET", "/api/sites", "", nil, other); l.Body.String() != "[]\n" {
		t.Fatalf("other sees %s", l.Body)
	}
	// Non-existent id looks exactly like a forbidden one.
	if r := e.do("GET", "/api/sites/99999", "", nil, other); r.Code != 404 {
		t.Fatalf("%d", r.Code)
	}
	// Admin sees and can read every site.
	if r := e.do("GET", "/api/sites/"+id, "", nil, adm); r.Code != 200 {
		t.Fatalf("admin: %d", r.Code)
	}
}

func TestDeleteSiteCallsHitsDelete(t *testing.T) {
	e, fh, changed := newSitesEnv(t)
	c := e.admin()
	r := e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c)
	id := siteID(r)
	if d := e.do("DELETE", "/api/sites/"+id, "", csrf, c); d.Code != 204 {
		t.Fatalf("%d", d.Code)
	}
	if len(fh.deleted) != 1 || strconv.Itoa(int(fh.deleted[0])) != id || *changed != 2 {
		t.Fatalf("deleted=%v changed=%d", fh.deleted, *changed)
	}
	if g := e.do("GET", "/api/sites/"+id, "", nil, c); g.Code != 404 {
		t.Fatalf("%d", g.Code)
	}
}

func TestPublicTokenGrantsReadOnly(t *testing.T) {
	e, _, _ := newSitesEnv(t)
	c := e.admin()
	id := siteID(e.do("POST", "/api/sites", `{"domain":"a.com","timezone":"Europe/Paris"}`, csrf, c))
	sh := e.do("POST", "/api/sites/"+id+"/share", "", csrf, c)
	tok, _ := sh.json()["public_token"].(string)
	if sh.Code != 200 || len(tok) < 20 {
		t.Fatalf("%d %s", sh.Code, sh.Body)
	}
	pub := e.do("GET", "/api/public/"+tok+"/site", "", nil) // no session at all
	if pub.Code != 200 || pub.json()["domain"] != "a.com" || pub.json()["timezone"] != "Europe/Paris" {
		t.Fatalf("%d %s", pub.Code, pub.Body)
	}
	if _, leaked := pub.json()["public_token"]; leaked {
		t.Fatal("public view must not echo the token")
	}
	if r := e.do("DELETE", "/api/public/"+tok+"/site", "", csrf); r.Code == 200 || r.Code == 204 {
		t.Fatalf("mutation through public token: %d", r.Code)
	}
	if r := e.do("GET", "/api/public/"+tok+"x/site", "", nil); r.Code != 404 {
		t.Fatalf("wrong token: %d", r.Code)
	}
}

func TestRevokedPublicTokenGives404(t *testing.T) {
	e, _, _ := newSitesEnv(t)
	c := e.admin()
	id := siteID(e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c))
	tok := e.do("POST", "/api/sites/"+id+"/share", "", csrf, c).json()["public_token"].(string)
	if r := e.do("DELETE", "/api/sites/"+id+"/share", "", csrf, c); r.Code != 204 {
		t.Fatalf("%d", r.Code)
	}
	if r := e.do("GET", "/api/public/"+tok+"/site", "", nil); r.Code != 404 {
		t.Fatalf("%d", r.Code)
	}
}

func newLimitedEnv(t *testing.T, max int) *env {
	t.Helper()
	m, err := meta.Open(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	svc := &auth.Service{Meta: m, Registration: "open"}
	e := &env{t: t, meta: m, svc: svc}
	e.h = NewRouter(Deps{Meta: m, Auth: svc, BaseURL: "http://localhost:8080", MaxSites: max})
	return e
}

func TestCreateSiteLimit(t *testing.T) {
	e := newLimitedEnv(t, 2)
	adm := e.admin()
	u, _ := e.user("u@example.org")
	mk := func(d string) resp { return e.do("POST", "/api/sites", `{"domain":"`+d+`"}`, csrf, u) }
	r1 := mk("a.com")
	if r1.Code != 201 || mk("b.com").Code != 201 {
		t.Fatal("first two must pass")
	}
	if r := mk("c.com"); r.Code != 403 || r.json()["error"] != "site limit reached" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if d := e.do("DELETE", "/api/sites/"+siteID(r1), "", csrf, u); d.Code != 204 {
		t.Fatalf("%d", d.Code)
	}
	if r := mk("c.com"); r.Code != 201 {
		t.Fatalf("slot not freed: %d %s", r.Code, r.Body)
	}
	for _, d := range []string{"x1.com", "x2.com", "x3.com"} {
		if r := e.do("POST", "/api/sites", `{"domain":"`+d+`"}`, csrf, adm); r.Code != 201 {
			t.Fatalf("admin exempt: %d", r.Code)
		}
	}
}

func TestStatusExposesMaxSites(t *testing.T) {
	if m := newLimitedEnv(t, 5).do("GET", "/api/auth/status", "", nil).json(); m["max_sites"] != float64(5) {
		t.Fatalf("%v", m)
	}
}
