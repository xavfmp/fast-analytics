package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"fastanalytics/internal/auth"
	"fastanalytics/internal/store/meta"
)

const pw = "correct horse battery"

type env struct {
	t    *testing.T
	h    http.Handler
	meta *meta.Store
	svc  *auth.Service
}

func newEnv(t *testing.T, mode string) *env {
	t.Helper()
	m, err := meta.Open(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	svc := &auth.Service{Meta: m, Registration: mode}
	return &env{t: t, meta: m, svc: svc, h: NewRouter(Deps{Meta: m, Auth: svc, BaseURL: "http://localhost:8080"})}
}

type resp struct {
	*httptest.ResponseRecorder
}

func (r resp) json() map[string]any {
	var m map[string]any
	json.Unmarshal(r.Body.Bytes(), &m)
	return m
}

func (e *env) do(method, path, body string, hdr map[string]string, cookies ...*http.Cookie) resp {
	e.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = "203.0.113.1:1000"
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	return resp{w}
}

var csrf = map[string]string{"X-Requested-With": "fa"}

func sessionCookie(r resp) *http.Cookie {
	for _, c := range r.Result().Cookies() {
		if c.Name == "fa_session" {
			return c
		}
	}
	return nil
}

// admin sets the instance up and returns the admin's session cookie.
func (e *env) admin() *http.Cookie {
	e.t.Helper()
	r := e.do("POST", "/api/auth/setup", `{"email":"root@x.org","password":"`+pw+`"}`, csrf)
	if r.Code != 201 {
		e.t.Fatalf("setup: %d %s", r.Code, r.Body)
	}
	return sessionCookie(r)
}

func (e *env) user(email string) (*http.Cookie, meta.Account) {
	e.t.Helper()
	h, _ := auth.HashPassword(pw)
	a, err := e.meta.CreateAccount(context.Background(), email, h, "user")
	if err != nil {
		e.t.Fatal(err)
	}
	r := e.do("POST", "/api/auth/login", `{"email":"`+email+`","password":"`+pw+`"}`, csrf)
	if r.Code != 200 {
		e.t.Fatalf("login: %d %s", r.Code, r.Body)
	}
	return sessionCookie(r), a
}

func TestStatusReportsNeedsSetup(t *testing.T) {
	e := newEnv(t, "invite")
	if m := e.do("GET", "/api/auth/status", "", nil).json(); m["needs_setup"] != true || m["registration"] != "invite" {
		t.Fatalf("%v", m)
	}
	e.admin()
	if m := e.do("GET", "/api/auth/status", "", nil).json(); m["needs_setup"] != false {
		t.Fatalf("%v", m)
	}
}

func TestSetupLoginMeLogout(t *testing.T) {
	e := newEnv(t, "invite")
	c := e.admin()
	if c == nil || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie: %+v", c)
	}
	me := e.do("GET", "/api/auth/me", "", nil, c)
	if me.Code != 200 || me.json()["email"] != "root@x.org" || me.json()["role"] != "admin" {
		t.Fatalf("%d %s", me.Code, me.Body)
	}
	if r := e.do("POST", "/api/auth/logout", "", csrf, c); r.Code != 204 {
		t.Fatalf("logout %d", r.Code)
	}
	if r := e.do("GET", "/api/auth/me", "", nil, c); r.Code != 401 {
		t.Fatalf("session must be invalid after logout, got %d", r.Code)
	}
}

func TestMeWithoutAuthIs401(t *testing.T) {
	if r := newEnv(t, "invite").do("GET", "/api/auth/me", "", nil); r.Code != 401 {
		t.Fatalf("%d", r.Code)
	}
}

func TestMutationWithoutCSRFHeaderRejected(t *testing.T) {
	e := newEnv(t, "invite")
	c := e.admin()
	if r := e.do("POST", "/api/auth/logout", "", nil, c); r.Code != 403 {
		t.Fatalf("got %d", r.Code)
	}
	if r := e.do("POST", "/api/auth/login", `{"email":"root@x.org","password":"`+pw+`"}`, nil); r.Code != 403 {
		t.Fatalf("login without header: %d", r.Code)
	}
	if r := e.do("GET", "/api/auth/me", "", nil, c); r.Code != 200 {
		t.Fatalf("session must survive a rejected request, got %d", r.Code)
	}
}

func TestLoginWrongPassword401(t *testing.T) {
	e := newEnv(t, "invite")
	e.admin()
	if r := e.do("POST", "/api/auth/login", `{"email":"root@x.org","password":"nope-nope-nope"}`, csrf); r.Code != 401 {
		t.Fatalf("%d", r.Code)
	}
}

func TestLoginLockoutReturns429(t *testing.T) {
	e := newEnv(t, "invite")
	e.admin()
	var last resp
	for i := 0; i < 5; i++ {
		last = e.do("POST", "/api/auth/login", `{"email":"root@x.org","password":"nope-nope-nope"}`, csrf)
	}
	if last.Code != 429 {
		t.Fatalf("%d", last.Code)
	}
}

func TestBearerTokenAuth(t *testing.T) {
	e := newEnv(t, "invite")
	c := e.admin()
	r := e.do("POST", "/api/tokens", `{"name":"ci"}`, csrf, c)
	tok, _ := r.json()["token"].(string)
	if r.Code != 201 || tok == "" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	// Bearer needs neither cookie nor CSRF header, even for mutations.
	me := e.do("GET", "/api/auth/me", "", map[string]string{"Authorization": "Bearer " + tok})
	if me.Code != 200 || me.json()["email"] != "root@x.org" {
		t.Fatalf("%d %s", me.Code, me.Body)
	}
	if r := e.do("POST", "/api/tokens", `{"name":"x"}`, map[string]string{"Authorization": "Bearer " + tok}); r.Code != 201 {
		t.Fatalf("bearer mutation: %d", r.Code)
	}
	if r := e.do("GET", "/api/auth/me", "", map[string]string{"Authorization": "Bearer wrong"}); r.Code != 401 {
		t.Fatalf("bad bearer: %d", r.Code)
	}
	list := e.do("GET", "/api/tokens", "", nil, c)
	if list.Code != 200 || strings.Contains(list.Body.String(), tok) {
		t.Fatalf("token list must not reveal secrets: %s", list.Body)
	}
}

func TestTokensAreOwnedByAccount(t *testing.T) {
	e := newEnv(t, "invite")
	adm := e.admin()
	e.do("POST", "/api/tokens", `{"name":"ci"}`, csrf, adm)
	uc, _ := e.user("u@x.org")
	if r := e.do("DELETE", "/api/tokens/1", "", csrf, uc); r.Code != 404 {
		t.Fatalf("deleting someone else's token: %d", r.Code)
	}
}

func TestAdminRoutesRequireAdminRole(t *testing.T) {
	e := newEnv(t, "invite")
	adm := e.admin()
	uc, _ := e.user("u@x.org")
	for _, rt := range [][2]string{{"POST", "/api/admin/invites"}, {"GET", "/api/admin/accounts"}} {
		if r := e.do(rt[0], rt[1], "{}", csrf, uc); r.Code != 403 {
			t.Fatalf("%v as user: %d", rt, r.Code)
		}
		if r := e.do(rt[0], rt[1], "{}", csrf); r.Code != 401 {
			t.Fatalf("%v anonymous: %d", rt, r.Code)
		}
		if r := e.do(rt[0], rt[1], "{}", csrf, adm); r.Code != 200 && r.Code != 201 {
			t.Fatalf("%v as admin: %d %s", rt, r.Code, r.Body)
		}
	}
}

func TestInviteFlowEndToEnd(t *testing.T) {
	e := newEnv(t, "invite")
	adm := e.admin()
	inv := e.do("POST", "/api/admin/invites", `{"role":"user"}`, csrf, adm)
	tok, _ := inv.json()["token"].(string)
	if inv.Code != 201 || tok == "" || !strings.Contains(inv.json()["url"].(string), tok) {
		t.Fatalf("%d %s", inv.Code, inv.Body)
	}
	reg := e.do("POST", "/api/auth/register", `{"email":"new@x.org","password":"`+pw+`","invite":"`+tok+`"}`, csrf)
	if reg.Code != 201 || sessionCookie(reg) == nil {
		t.Fatalf("%d %s", reg.Code, reg.Body)
	}
	if r := e.do("POST", "/api/auth/register", `{"email":"x@x.org","password":"`+pw+`","invite":"`+tok+`"}`, csrf); r.Code != 400 {
		t.Fatalf("reused invite: %d", r.Code)
	}
}

func TestAdminCanCreateDisableAndResetAccounts(t *testing.T) {
	e := newEnv(t, "closed")
	adm := e.admin()
	r := e.do("POST", "/api/admin/accounts", `{"email":"u@x.org","password":"`+pw+`","role":"user"}`, csrf, adm)
	if r.Code != 201 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	id := int(r.json()["id"].(float64))
	path := "/api/admin/accounts/" + itoa(id)
	if r := e.do("PATCH", path, `{"password":"another long password"}`, csrf, adm); r.Code != 204 {
		t.Fatalf("reset: %d", r.Code)
	}
	if r := e.do("POST", "/api/auth/login", `{"email":"u@x.org","password":"another long password"}`, csrf); r.Code != 200 {
		t.Fatalf("login with new password: %d", r.Code)
	}
	if r := e.do("PATCH", path, `{"disabled":true}`, csrf, adm); r.Code != 204 {
		t.Fatalf("disable: %d", r.Code)
	}
	if r := e.do("POST", "/api/auth/login", `{"email":"u@x.org","password":"another long password"}`, csrf); r.Code != 401 {
		t.Fatalf("disabled login: %d", r.Code)
	}
}

func TestAdminCannotDisableSelf(t *testing.T) {
	e := newEnv(t, "invite")
	adm := e.admin()
	if r := e.do("PATCH", "/api/admin/accounts/1", `{"disabled":true}`, csrf, adm); r.Code != 400 {
		t.Fatalf("%d", r.Code)
	}
}

func itoa(i int) string { return strconv.Itoa(i) }

const newPw = "a brand new passphrase"

func loginCookie(e *env, email, password string) (*http.Cookie, int) {
	r := e.do("POST", "/api/auth/login", `{"email":"`+email+`","password":"`+password+`"}`, csrf)
	return sessionCookie(r), r.Code
}

func TestChangePasswordRoute(t *testing.T) {
	e := newEnv(t, "invite")
	c1, _ := e.user("a@x.org")
	c2, code := loginCookie(e, "a@x.org", pw)
	if code != 200 {
		t.Fatalf("second login %d", code)
	}
	r := e.do("POST", "/api/auth/password", `{"current":"`+pw+`","new":"`+newPw+`"}`, csrf, c1)
	if r.Code != 204 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if r := e.do("GET", "/api/auth/me", "", nil, c1); r.Code != 200 {
		t.Fatalf("current session must survive, got %d", r.Code)
	}
	if r := e.do("GET", "/api/auth/me", "", nil, c2); r.Code != 401 {
		t.Fatalf("other session must end, got %d", r.Code)
	}
	if _, code := loginCookie(e, "a@x.org", pw); code != 401 {
		t.Fatalf("old password still works: %d", code)
	}
	if _, code := loginCookie(e, "a@x.org", newPw); code != 200 {
		t.Fatalf("new password refused: %d", code)
	}
}

func TestChangePasswordRouteErrors(t *testing.T) {
	e := newEnv(t, "invite")
	c, _ := e.user("a@x.org")
	post := func(body string, hdr map[string]string, cookies ...*http.Cookie) resp {
		return e.do("POST", "/api/auth/password", body, hdr, cookies...)
	}
	if r := post(`{"current":"`+pw+`","new":"123456789"}`, csrf, c); r.Code != 400 {
		t.Fatalf("short: %d", r.Code)
	}
	if r := post(`{"current":"`+pw+`","new":"`+pw+`"}`, csrf, c); r.Code != 400 {
		t.Fatalf("same: %d", r.Code)
	}
	if r := post(`{"current":"`+pw+`","new":"`+newPw+`"}`, csrf); r.Code != 401 {
		t.Fatalf("no cookie: %d", r.Code)
	}
	if r := post(`{"current":"`+pw+`","new":"`+newPw+`"}`, nil, c); r.Code != 403 {
		t.Fatalf("no csrf header: %d", r.Code)
	}
	if r := post(`{"current":"wrong-password","new":"`+newPw+`"}`, csrf, c); r.Code != 401 {
		t.Fatalf("wrong current: %d", r.Code)
	}
	for i := 0; i < 2; i++ {
		post(`{"current":"wrong-password","new":"`+newPw+`"}`, csrf, c)
	}
	r := post(`{"current":"`+pw+`","new":"`+newPw+`"}`, csrf, c)
	if r.Code != 429 || r.Header().Get("Retry-After") == "" {
		t.Fatalf("lockout: %d %v", r.Code, r.Header())
	}
	if _, code := loginCookie(e, "a@x.org", pw); code != 200 {
		t.Fatalf("password must be unchanged: %d", code)
	}
}

func TestChangePasswordRouteRefusesApiTokens(t *testing.T) {
	e := newEnv(t, "invite")
	c, _ := e.user("a@x.org")
	tok := e.do("POST", "/api/tokens", `{"name":"script"}`, csrf, c).json()["token"].(string)
	r := e.do("POST", "/api/auth/password", `{"current":"`+pw+`","new":"`+newPw+`"}`, map[string]string{"Authorization": "Bearer " + tok})
	if r.Code != 403 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if _, code := loginCookie(e, "a@x.org", pw); code != 200 {
		t.Fatalf("password must be unchanged: %d", code)
	}
}

type apiMailer struct{ sent []string }

func (m *apiMailer) Send(_ context.Context, to, _, body string) error {
	m.sent = append(m.sent, to+"\n"+body)
	return nil
}

// mailEnv is an env whose service has a mailer; delivery runs in the background,
// so tests poll for it.
func mailEnv(t *testing.T) (*env, *apiMailer) {
	e := newEnv(t, "invite")
	m := &apiMailer{}
	e.svc.Mail, e.svc.BaseURL = m, "http://x.test"
	return e, m
}

func waitSent(t *testing.T, m *apiMailer, n int) {
	t.Helper()
	for i := 0; i < 100; i++ {
		if len(m.sent) >= n {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected %d mails, got %d", n, len(m.sent))
}

func TestStatusReportsMail(t *testing.T) {
	e := newEnv(t, "invite")
	if m := e.do("GET", "/api/auth/status", "", nil).json(); m["mail"] != false {
		t.Fatalf("%v", m)
	}
	e2, _ := mailEnv(t)
	if m := e2.do("GET", "/api/auth/status", "", nil).json(); m["mail"] != true {
		t.Fatalf("%v", m)
	}
}

func TestForgotWithoutMailerIs404(t *testing.T) {
	e := newEnv(t, "invite")
	if r := e.do("POST", "/api/auth/forgot", `{"email":"a@x.org"}`, csrf); r.Code != 404 {
		t.Fatalf("%d", r.Code)
	}
}

func TestForgotAnswersTheSameForKnownAndUnknown(t *testing.T) {
	e, m := mailEnv(t)
	e.user("a@x.org")
	known := e.do("POST", "/api/auth/forgot", `{"email":"a@x.org"}`, csrf)
	unknown := e.do("POST", "/api/auth/forgot", `{"email":"ghost@x.org"}`, csrf)
	if known.Code != 202 || unknown.Code != 202 || known.Body.String() != unknown.Body.String() {
		t.Fatalf("%d %q vs %d %q", known.Code, known.Body, unknown.Code, unknown.Body)
	}
	waitSent(t, m, 1)
	time.Sleep(50 * time.Millisecond)
	if len(m.sent) != 1 {
		t.Fatalf("only the known account gets a mail: %d", len(m.sent))
	}
}

func TestResetFlowEndToEnd(t *testing.T) {
	e, m := mailEnv(t)
	c, _ := e.user("a@x.org")
	e.do("POST", "/api/auth/forgot", `{"email":"a@x.org"}`, csrf)
	waitSent(t, m, 1)
	g := regexp.MustCompile(`#/reset\?token=([A-Za-z0-9_-]+)`).FindStringSubmatch(m.sent[0])
	if g == nil {
		t.Fatalf("no link: %q", m.sent[0])
	}
	tok := g[1]
	if r := e.do("POST", "/api/auth/reset", `{"token":"`+tok+`","password":"short"}`, csrf); r.Code != 400 {
		t.Fatalf("weak password: %d", r.Code)
	}
	if r := e.do("POST", "/api/auth/reset", `{"token":"`+tok+`","password":"`+newPw+`"}`, csrf); r.Code != 204 {
		t.Fatalf("reset: %d %s", r.Code, r.Body)
	}
	if r := e.do("GET", "/api/auth/me", "", nil, c); r.Code != 401 {
		t.Fatalf("old session must end: %d", r.Code)
	}
	if _, code := loginCookie(e, "a@x.org", newPw); code != 200 {
		t.Fatalf("new password: %d", code)
	}
	if r := e.do("POST", "/api/auth/reset", `{"token":"`+tok+`","password":"another passphrase"}`, csrf); r.Code != 400 {
		t.Fatalf("token reuse: %d", r.Code)
	}
	if r := e.do("POST", "/api/auth/reset", `{"token":"made-up","password":"`+newPw+`"}`, csrf); r.Code != 400 {
		t.Fatalf("unknown token: %d", r.Code)
	}
}

func codeNow(secret string, plus time.Duration) string {
	return auth.TOTPNow(secret, time.Now().Add(plus))
}

// enable2FA turns 2FA on for the cookie's account and returns secret and recovery codes.
func enable2FA(t *testing.T, e *env, c *http.Cookie) (string, []any) {
	t.Helper()
	r := e.do("POST", "/api/auth/2fa/setup", "", csrf, c)
	if r.Code != 200 || r.json()["secret"] == "" || !strings.HasPrefix(r.json()["uri"].(string), "otpauth://") {
		t.Fatalf("setup: %d %s", r.Code, r.Body)
	}
	secret := r.json()["secret"].(string)
	r = e.do("POST", "/api/auth/2fa/enable", `{"code":"`+codeNow(secret, 0)+`"}`, csrf, c)
	if r.Code != 200 {
		t.Fatalf("enable: %d %s", r.Code, r.Body)
	}
	codes := r.json()["recovery_codes"].([]any)
	if len(codes) != 10 {
		t.Fatalf("codes: %v", codes)
	}
	return secret, codes
}

func TestTwoFactorLoginRoutes(t *testing.T) {
	e := newEnv(t, "invite")
	c, _ := e.user("a@x.org")
	secret, _ := enable2FA(t, e, c)
	if m := e.do("GET", "/api/auth/me", "", nil, c).json(); m["two_factor"] != true {
		t.Fatalf("me must report two_factor: %v", m)
	}
	r := e.do("POST", "/api/auth/login", `{"email":"a@x.org","password":"`+pw+`"}`, csrf)
	if r.Code != 200 || r.json()["two_factor"] != true || r.json()["ticket"] == "" || sessionCookie(r) != nil {
		t.Fatalf("password step: %d %s cookie=%v", r.Code, r.Body, sessionCookie(r))
	}
	ticket := r.json()["ticket"].(string)
	if r := e.do("POST", "/api/auth/login/2fa", `{"ticket":"`+ticket+`","code":"000000"}`, csrf); r.Code != 401 {
		t.Fatalf("wrong code: %d", r.Code)
	}
	r = e.do("POST", "/api/auth/login/2fa", `{"ticket":"`+ticket+`","code":"`+codeNow(secret, 30*time.Second)+`"}`, csrf)
	sc := sessionCookie(r)
	if r.Code != 200 || sc == nil || r.json()["email"] != "a@x.org" {
		t.Fatalf("second step: %d %s", r.Code, r.Body)
	}
	if r := e.do("GET", "/api/auth/me", "", nil, sc); r.Code != 200 {
		t.Fatalf("session: %d", r.Code)
	}
	if r := e.do("POST", "/api/auth/login/2fa", `{"ticket":"`+ticket+`","code":"123456"}`, csrf); r.Code != 401 || !strings.Contains(r.Body.String(), "expired") {
		t.Fatalf("spent ticket: %d %s", r.Code, r.Body)
	}
}

func TestTwoFactorDisableAndRecoveryRoutes(t *testing.T) {
	e := newEnv(t, "invite")
	c, _ := e.user("a@x.org")
	_, codes := enable2FA(t, e, c)
	body := func(p, code string) string { return `{"password":"` + p + `","code":"` + code + `"}` }
	if r := e.do("POST", "/api/auth/2fa/disable", body("wrong-password", codes[0].(string)), csrf, c); r.Code != 401 {
		t.Fatalf("wrong password: %d", r.Code)
	}
	if r := e.do("POST", "/api/auth/2fa/disable", body(pw, "000000"), csrf, c); r.Code != 401 {
		t.Fatalf("wrong code: %d", r.Code)
	}
	r := e.do("POST", "/api/auth/2fa/recovery", `{"password":"`+pw+`"}`, csrf, c)
	fresh := r.json()["recovery_codes"].([]any)
	if r.Code != 200 || len(fresh) != 10 {
		t.Fatalf("regenerate: %d %s", r.Code, r.Body)
	}
	if r := e.do("POST", "/api/auth/2fa/disable", body(pw, codes[0].(string)), csrf, c); r.Code != 401 {
		t.Fatalf("regenerated codes must kill the old ones: %d", r.Code)
	}
	if r := e.do("POST", "/api/auth/2fa/disable", body(pw, fresh[0].(string)), csrf, c); r.Code != 204 {
		t.Fatalf("disable: %d %s", r.Code, r.Body)
	}
	if _, code := loginCookie(e, "a@x.org", pw); code != 200 {
		t.Fatalf("login without 2FA: %d", code)
	}
}

func TestTwoFactorRoutesRefuseApiTokensAndAnonymous(t *testing.T) {
	e := newEnv(t, "invite")
	c, _ := e.user("a@x.org")
	tok := e.do("POST", "/api/tokens", `{"name":"script"}`, csrf, c).json()["token"].(string)
	bearer := map[string]string{"Authorization": "Bearer " + tok, "X-Requested-With": "fa"}
	for _, p := range []string{"/api/auth/2fa/setup", "/api/auth/2fa/enable", "/api/auth/2fa/disable", "/api/auth/2fa/recovery"} {
		if r := e.do("POST", p, `{}`, bearer); r.Code != 403 {
			t.Fatalf("%s with a token: %d", p, r.Code)
		}
		if r := e.do("POST", p, `{}`, csrf); r.Code != 401 {
			t.Fatalf("%s anonymous: %d", p, r.Code)
		}
	}
}

func TestTwoFactorSetupTwiceAndEnableWrongCode(t *testing.T) {
	e := newEnv(t, "invite")
	c, _ := e.user("a@x.org")
	if r := e.do("POST", "/api/auth/2fa/enable", `{"code":"123456"}`, csrf, c); r.Code != 409 {
		t.Fatalf("enable without setup: %d", r.Code)
	}
	e.do("POST", "/api/auth/2fa/setup", "", csrf, c)
	if r := e.do("POST", "/api/auth/2fa/enable", `{"code":"000000"}`, csrf, c); r.Code != 401 {
		t.Fatalf("wrong code: %d", r.Code)
	}
	enable2FA(t, e, c)
	if r := e.do("POST", "/api/auth/2fa/setup", "", csrf, c); r.Code != 409 {
		t.Fatalf("setup while enabled: %d", r.Code)
	}
}

func openVerifyEnv(t *testing.T) (*env, *apiMailer) {
	e := newEnv(t, "open")
	m := &apiMailer{}
	e.svc.Mail, e.svc.BaseURL = m, "http://x.test"
	e.admin()
	return e, m
}

var verifyLinkRe = regexp.MustCompile(`#/verify\?token=([A-Za-z0-9_-]+)`)

func TestRegisterThenVerifyOverHTTP(t *testing.T) {
	e, m := openVerifyEnv(t)
	r := e.do("POST", "/api/auth/register", `{"email":"n@x.org","password":"`+pw+`"}`, csrf)
	if r.Code != 202 || r.json()["verify"] != true || len(r.Result().Cookies()) != 0 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	waitSent(t, m, 1)
	g := verifyLinkRe.FindStringSubmatch(m.sent[0])
	if g == nil {
		t.Fatalf("no link: %q", m.sent[0])
	}
	v := e.do("POST", "/api/auth/verify", `{"token":"`+g[1]+`"}`, csrf)
	if v.Code != 201 || v.json()["email"] != "n@x.org" || sessionCookie(v) == nil {
		t.Fatalf("%d %s", v.Code, v.Body)
	}
	if again := e.do("POST", "/api/auth/verify", `{"token":"`+g[1]+`"}`, csrf); again.Code != 400 {
		t.Fatalf("reuse: %d", again.Code)
	}
}

func TestRegisterRefusesDisposable400(t *testing.T) {
	e, m := openVerifyEnv(t)
	r := e.do("POST", "/api/auth/register", `{"email":"x@yopmail.com","password":"`+pw+`"}`, csrf)
	if r.Code != 400 || r.json()["error"] != "disposable email addresses are not accepted" || len(m.sent) != 0 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
}

func TestOpenRegistrationWithoutMailCreatesTheAccountDirectly(t *testing.T) {
	e := newEnv(t, "open")
	e.admin()
	if r := e.do("POST", "/api/auth/register", `{"email":"d@x.org","password":"`+pw+`"}`, csrf); r.Code != 201 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if r := e.do("POST", "/api/auth/register", `{"email":"d@mailinator.com","password":"`+pw+`"}`, csrf); r.Code != 400 {
		t.Fatalf("disposable must be refused without mail too: %d", r.Code)
	}
}
