package passkey

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fastanalytics/internal/passkey/passkeytest"
	"fastanalytics/internal/store/meta"
)

func post(t *testing.T, body []byte) *http.Request {
	t.Helper()
	r := httptest.NewRequest("POST", "/x", strings.NewReader(string(body)))
	r.Header.Set("Content-Type", "application/json")
	return r
}

const origin = "https://stats.example.org"

func setup(t *testing.T) (*Manager, *meta.Store, meta.Account) {
	t.Helper()
	m, err := meta.Open(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	acc, err := m.CreateAccount(context.Background(), "a@x.org", "hash", "user")
	if err != nil {
		t.Fatal(err)
	}
	mgr, err := New(origin, m)
	if err != nil {
		t.Fatal(err)
	}
	return mgr, m, acc
}

func register(t *testing.T, mgr *Manager, acc meta.Account, au *passkeytest.Authenticator, name string) error {
	t.Helper()
	ctx := context.Background()
	id, opts, err := mgr.BeginRegistration(ctx, acc)
	if err != nil {
		t.Fatal(err)
	}
	return mgr.FinishRegistration(ctx, acc, id, name, post(t, au.Create(opts)))
}

func TestRegisterThenLoginWithoutUsername(t *testing.T) {
	mgr, m, acc := setup(t)
	ctx := context.Background()
	au := passkeytest.New(origin, "stats.example.org")
	if err := register(t, mgr, acc, au, "Téléphone"); err != nil {
		t.Fatalf("register: %v", err)
	}
	list, _ := m.ListPasskeys(ctx, acc.ID)
	if len(list) != 1 || list[0].Name != "Téléphone" {
		t.Fatalf("%+v", list)
	}
	id, opts, err := mgr.BeginLogin()
	if err != nil {
		t.Fatal(err)
	}
	if len(opts.Response.AllowedCredentials) != 0 {
		t.Fatal("a discoverable login must not name credentials")
	}
	got, err := mgr.FinishLogin(ctx, id, post(t, au.Get(opts)))
	if err != nil || got.ID != acc.ID {
		t.Fatalf("login: %+v %v", got, err)
	}
	if l, _ := m.ListPasskeys(ctx, acc.ID); l[0].LastUsedAt == 0 {
		t.Fatal("last use must be recorded")
	}
	// a second login works and the counter keeps advancing
	id, opts, _ = mgr.BeginLogin()
	if _, err := mgr.FinishLogin(ctx, id, post(t, au.Get(opts))); err != nil {
		t.Fatalf("second login: %v", err)
	}
}

func TestLoginChallengeIsSingleUse(t *testing.T) {
	mgr, _, acc := setup(t)
	ctx := context.Background()
	au := passkeytest.New(origin, "stats.example.org")
	register(t, mgr, acc, au, "k")
	id, opts, _ := mgr.BeginLogin()
	body := au.Get(opts)
	if _, err := mgr.FinishLogin(ctx, id, post(t, body)); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.FinishLogin(ctx, id, post(t, body)); !errors.Is(err, ErrExpired) {
		t.Fatalf("replayed ceremony: %v", err)
	}
	if _, err := mgr.FinishLogin(ctx, "unknown", post(t, body)); !errors.Is(err, ErrExpired) {
		t.Fatalf("unknown ceremony: %v", err)
	}
}

func TestLoginExpires(t *testing.T) {
	mgr, _, acc := setup(t)
	ctx := context.Background()
	au := passkeytest.New(origin, "stats.example.org")
	register(t, mgr, acc, au, "k")
	now := time.Now()
	mgr.now = func() time.Time { return now }
	id, opts, _ := mgr.BeginLogin()
	now = now.Add(6 * time.Minute)
	if _, err := mgr.FinishLogin(ctx, id, post(t, au.Get(opts))); !errors.Is(err, ErrExpired) {
		t.Fatalf("%v", err)
	}
}

func TestLoginRefusesUnverifiedUser(t *testing.T) {
	mgr, _, acc := setup(t)
	au := passkeytest.New(origin, "stats.example.org")
	register(t, mgr, acc, au, "k")
	au.NoUV = true
	id, opts, _ := mgr.BeginLogin()
	if _, err := mgr.FinishLogin(context.Background(), id, post(t, au.Get(opts))); err == nil {
		t.Fatal("user verification is required for a passkey login")
	}
}

func TestRegistrationRefusesUnverifiedUser(t *testing.T) {
	mgr, _, acc := setup(t)
	au := passkeytest.New(origin, "stats.example.org")
	au.NoUV = true
	if err := register(t, mgr, acc, au, "k"); err == nil {
		t.Fatal("registration without user verification must fail")
	}
}

func TestLoginRefusesWrongOriginAndUnknownCredential(t *testing.T) {
	mgr, _, acc := setup(t)
	ctx := context.Background()
	au := passkeytest.New(origin, "stats.example.org")
	register(t, mgr, acc, au, "k")
	evil := *au
	evil.Origin = "https://evil.example.com"
	id, opts, _ := mgr.BeginLogin()
	if _, err := mgr.FinishLogin(ctx, id, post(t, evil.Get(opts))); err == nil {
		t.Fatal("a foreign origin must be refused")
	}
	stranger := passkeytest.New(origin, "stats.example.org")
	stranger.SetUserHandle(au.UserHandle())
	id, opts, _ = mgr.BeginLogin()
	if _, err := mgr.FinishLogin(ctx, id, post(t, stranger.Get(opts))); err == nil {
		t.Fatal("an unregistered credential must be refused")
	}
}

func TestDisabledAccountCannotUsePasskey(t *testing.T) {
	mgr, m, acc := setup(t)
	au := passkeytest.New(origin, "stats.example.org")
	register(t, mgr, acc, au, "k")
	m.SetDisabled(context.Background(), acc.ID, true)
	id, opts, _ := mgr.BeginLogin()
	if _, err := mgr.FinishLogin(context.Background(), id, post(t, au.Get(opts))); err == nil {
		t.Fatal("a disabled account must not log in")
	}
}

func TestRegistrationRulesAndLimit(t *testing.T) {
	mgr, m, acc := setup(t)
	ctx := context.Background()
	au := passkeytest.New(origin, "stats.example.org")
	if err := register(t, mgr, acc, au, "  "); err != nil {
		t.Fatalf("blank name falls back to a default: %v", err)
	}
	if l, _ := m.ListPasskeys(ctx, acc.ID); l[0].Name == "" {
		t.Fatal("default name expected")
	}
	// the same authenticator cannot be registered twice
	if err := register(t, mgr, acc, au, "again"); err == nil {
		t.Fatal("duplicate credential")
	}
	for i := 1; i < MaxPerAccount; i++ {
		if err := register(t, mgr, acc, passkeytest.New(origin, "stats.example.org"), "k"); err != nil {
			t.Fatalf("passkey %d: %v", i, err)
		}
	}
	if _, _, err := mgr.BeginRegistration(ctx, acc); !errors.Is(err, ErrTooMany) {
		t.Fatalf("limit: %v", err)
	}
}

func TestRegistrationCeremonyBelongsToItsAccount(t *testing.T) {
	mgr, m, acc := setup(t)
	ctx := context.Background()
	other, _ := m.CreateAccount(ctx, "b@x.org", "hash", "user")
	id, opts, _ := mgr.BeginRegistration(ctx, acc)
	au := passkeytest.New(origin, "stats.example.org")
	if err := mgr.FinishRegistration(ctx, other, id, "k", post(t, au.Create(opts))); !errors.Is(err, ErrExpired) {
		t.Fatalf("another account must not finish it: %v", err)
	}
}

func TestNewRejectsBadBaseURL(t *testing.T) {
	m, _ := meta.Open(filepath.Join(t.TempDir(), "meta.db"))
	defer m.Close()
	if _, err := New("not a url", m); err == nil {
		t.Fatal("expected an error")
	}
}
