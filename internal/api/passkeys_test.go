package api

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/go-webauthn/webauthn/protocol"

	"fastanalytics/internal/auth"
	"fastanalytics/internal/passkey"
	"fastanalytics/internal/passkey/passkeytest"
	"fastanalytics/internal/store/meta"
)

func passkeyEnv(t *testing.T) (*env, *passkeytest.Authenticator) {
	t.Helper()
	m, err := meta.Open(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	svc := &auth.Service{Meta: m, Registration: "invite"}
	pk, err := passkey.New("http://localhost:8080", m)
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, meta: m, svc: svc, h: NewRouter(Deps{Meta: m, Auth: svc, BaseURL: "http://localhost:8080", Passkeys: pk})}
	return e, passkeytest.New("http://localhost:8080", "localhost")
}

// addPasskey registers au for the cookie's account through the API.
func addPasskey(t *testing.T, e *env, c *http.Cookie, au *passkeytest.Authenticator, name string) resp {
	t.Helper()
	r := e.do("POST", "/api/auth/passkeys/begin", "", csrf, c)
	if r.Code != 200 {
		t.Fatalf("begin: %d %s", r.Code, r.Body)
	}
	var b struct {
		Session string                      `json:"session"`
		Options protocol.CredentialCreation `json:"options"`
	}
	json.Unmarshal(r.Body.Bytes(), &b)
	return e.do("POST", "/api/auth/passkeys/finish?session="+b.Session+"&name="+name, string(au.Create(&b.Options)), csrf, c)
}

// passkeyLogin runs the discoverable login with au.
func passkeyLogin(t *testing.T, e *env, au *passkeytest.Authenticator) resp {
	t.Helper()
	r := e.do("POST", "/api/auth/passkey/begin", "", csrf)
	if r.Code != 200 {
		t.Fatalf("login begin: %d %s", r.Code, r.Body)
	}
	var b struct {
		Session string                       `json:"session"`
		Options protocol.CredentialAssertion `json:"options"`
	}
	json.Unmarshal(r.Body.Bytes(), &b)
	return e.do("POST", "/api/auth/passkey/finish?session="+b.Session, string(au.Get(&b.Options)), csrf)
}

func TestPasskeyRegisterListLogin(t *testing.T) {
	e, au := passkeyEnv(t)
	if m := e.do("GET", "/api/auth/status", "", nil).json(); m["passkeys"] != true {
		t.Fatalf("status must advertise passkeys: %v", m)
	}
	c, _ := e.user("a@x.org")
	r := addPasskey(t, e, c, au, "T%C3%A9l%C3%A9phone")
	if r.Code != 201 || r.json()["name"] != "Téléphone" {
		t.Fatalf("finish: %d %s", r.Code, r.Body)
	}
	list := e.do("GET", "/api/auth/passkeys", "", nil, c)
	var items []map[string]any
	json.Unmarshal(list.Body.Bytes(), &items)
	if list.Code != 200 || len(items) != 1 || items[0]["name"] != "Téléphone" {
		t.Fatalf("list: %d %s", list.Code, list.Body)
	}
	if strings.Contains(list.Body.String(), "publicKey") {
		t.Fatal("the list must not expose key material")
	}
	l := passkeyLogin(t, e, au)
	sc := sessionCookie(l)
	if l.Code != 200 || sc == nil || l.json()["email"] != "a@x.org" {
		t.Fatalf("login: %d %s", l.Code, l.Body)
	}
	if r := e.do("GET", "/api/auth/me", "", nil, sc); r.Code != 200 {
		t.Fatalf("session: %d", r.Code)
	}
}

func TestPasskeyLoginSkipsTwoFactor(t *testing.T) {
	e, au := passkeyEnv(t)
	c, _ := e.user("a@x.org")
	enable2FA(t, e, c)
	addPasskey(t, e, c, au, "k")
	if r := passkeyLogin(t, e, au); r.Code != 200 || sessionCookie(r) == nil {
		t.Fatalf("a verified passkey replaces password and code: %d %s", r.Code, r.Body)
	}
}

func TestPasskeyLoginFailures(t *testing.T) {
	e, au := passkeyEnv(t)
	c, acc := e.user("a@x.org")
	addPasskey(t, e, c, au, "k")
	stranger := passkeytest.New("http://localhost:8080", "localhost")
	stranger.SetUserHandle(au.UserHandle())
	if r := passkeyLogin(t, e, stranger); r.Code != 401 || sessionCookie(r) != nil {
		t.Fatalf("unknown credential: %d", r.Code)
	}
	if r := e.do("POST", "/api/auth/passkey/finish?session=nope", "{}", csrf); r.Code != 400 {
		t.Fatalf("unknown ceremony: %d", r.Code)
	}
	e.meta.SetDisabled(context.Background(), acc.ID, true)
	if r := passkeyLogin(t, e, au); r.Code != 401 {
		t.Fatalf("disabled account: %d", r.Code)
	}
}

func TestPasskeyManagementIsPerAccountAndSessionOnly(t *testing.T) {
	e, au := passkeyEnv(t)
	c, _ := e.user("a@x.org")
	other, _ := e.user("b@x.org")
	addPasskey(t, e, c, au, "k")
	var items []map[string]any
	json.Unmarshal(e.do("GET", "/api/auth/passkeys", "", nil, c).Body.Bytes(), &items)
	id := strconv.Itoa(int(items[0]["id"].(float64)))
	if r := e.do("PATCH", "/api/auth/passkeys/"+id, `{"name":"x"}`, csrf, other); r.Code != 404 {
		t.Fatalf("rename someone else's: %d", r.Code)
	}
	if r := e.do("DELETE", "/api/auth/passkeys/"+id, "", csrf, other); r.Code != 404 {
		t.Fatalf("delete someone else's: %d", r.Code)
	}
	if r := e.do("PATCH", "/api/auth/passkeys/"+id, `{"name":"Clé USB"}`, csrf, c); r.Code != 204 {
		t.Fatalf("rename: %d %s", r.Code, r.Body)
	}
	tok := e.do("POST", "/api/tokens", `{"name":"script"}`, csrf, c).json()["token"].(string)
	bearer := map[string]string{"Authorization": "Bearer " + tok, "X-Requested-With": "fa"}
	if r := e.do("DELETE", "/api/auth/passkeys/"+id, "", bearer); r.Code != 403 {
		t.Fatalf("api token must not manage passkeys: %d", r.Code)
	}
	if r := e.do("DELETE", "/api/auth/passkeys/"+id, "", csrf, c); r.Code != 204 {
		t.Fatalf("delete: %d", r.Code)
	}
	if r := passkeyLogin(t, e, au); r.Code != 401 {
		t.Fatalf("a deleted passkey must stop working: %d", r.Code)
	}
}

func TestPasskeyRoutesAbsentWhenDisabled(t *testing.T) {
	e := newEnv(t, "invite")
	if m := e.do("GET", "/api/auth/status", "", nil).json(); m["passkeys"] != false {
		t.Fatalf("%v", m)
	}
	if r := e.do("POST", "/api/auth/passkey/begin", "", csrf); r.Code != 404 {
		t.Fatalf("%d", r.Code)
	}
}

func TestPasskeyRegistrationNeedsSession(t *testing.T) {
	e, _ := passkeyEnv(t)
	if r := e.do("POST", "/api/auth/passkeys/begin", "", csrf); r.Code != 401 {
		t.Fatalf("%d", r.Code)
	}
}
