package meta

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func mustAccount(t *testing.T, s *Store, email, role string) Account {
	t.Helper()
	a, err := s.CreateAccount(context.Background(), email, "hash", role)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestOpenIsIdempotent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "meta.db")
	for i := 0; i < 2; i++ {
		s, err := Open(p)
		if err != nil {
			t.Fatalf("open #%d: %v", i, err)
		}
		s.Close()
	}
}

func TestCreateAccountDuplicateEmailConflict(t *testing.T) {
	s := newStore(t)
	mustAccount(t, s, "a@x.org", "user")
	_, err := s.CreateAccount(context.Background(), "A@X.org", "h", "user")
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}

func TestSessionRoundTripAndExpiry(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	a := mustAccount(t, s, "a@x.org", "user")
	tok, err := s.CreateSession(ctx, a.ID, "ua", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.SessionAccount(ctx, tok)
	if err != nil || got.ID != a.ID {
		t.Fatalf("got %+v, %v", got, err)
	}
	expired, _ := s.CreateSession(ctx, a.ID, "ua", -time.Minute)
	if _, err := s.SessionAccount(ctx, expired); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if err := s.DeleteSession(ctx, tok); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SessionAccount(ctx, tok); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound after delete, got %v", err)
	}
}

func TestSessionTokenNotStoredInClear(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	a := mustAccount(t, s, "a@x.org", "user")
	tok, _ := s.CreateSession(ctx, a.ID, "ua", time.Hour)
	api, _ := s.CreateAPIToken(ctx, a.ID, "ci")
	inv, _ := s.CreateInvite(ctx, a.ID, "user", time.Hour)
	for _, q := range []struct{ sql, tok string }{
		{"SELECT token_hash FROM sessions", tok},
		{"SELECT token_hash FROM api_tokens", api},
		{"SELECT token_hash FROM invites", inv},
	} {
		var h string
		if err := s.db.QueryRow(q.sql).Scan(&h); err != nil {
			t.Fatal(err)
		}
		if h == q.tok || h == "" {
			t.Fatalf("%s stores the token in clear", q.sql)
		}
	}
}

func TestAPITokenRoundTrip(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	a := mustAccount(t, s, "a@x.org", "user")
	tok, _ := s.CreateAPIToken(ctx, a.ID, "ci")
	got, err := s.APITokenAccount(ctx, tok)
	if err != nil || got.ID != a.ID {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err := s.APITokenAccount(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestInviteSingleUse(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	admin := mustAccount(t, s, "admin@x.org", "admin")
	u := mustAccount(t, s, "u@x.org", "user")
	tok, _ := s.CreateInvite(ctx, admin.ID, "user", time.Hour)
	if err := s.ConsumeInvite(ctx, tok, u.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.ConsumeInvite(ctx, tok, u.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second use: want ErrNotFound, got %v", err)
	}
}

func TestInviteExpired(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	admin := mustAccount(t, s, "admin@x.org", "admin")
	u := mustAccount(t, s, "u@x.org", "user")
	tok, _ := s.CreateInvite(ctx, admin.ID, "user", -time.Minute)
	if err := s.ConsumeInvite(ctx, tok, u.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestSiteForAccountHidesOthersSites(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	a := mustAccount(t, s, "a@x.org", "user")
	b := mustAccount(t, s, "b@x.org", "user")
	adm := mustAccount(t, s, "adm@x.org", "admin")
	site, err := s.CreateSite(ctx, a.ID, "a.com", "Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SiteForAccount(ctx, site.ID, a); err != nil {
		t.Fatalf("owner: %v", err)
	}
	if _, err := s.SiteForAccount(ctx, site.ID, b); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other user: want ErrNotFound, got %v", err)
	}
	if _, err := s.SiteForAccount(ctx, site.ID, adm); err != nil {
		t.Fatalf("admin: %v", err)
	}
	if l, _ := s.ListSites(ctx, b); len(l) != 0 {
		t.Fatalf("b sees %d sites", len(l))
	}
	if l, _ := s.ListSites(ctx, adm); len(l) != 1 {
		t.Fatalf("admin sees %d sites", len(l))
	}
}

func TestDomainUnique(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	a := mustAccount(t, s, "a@x.org", "user")
	if _, err := s.CreateSite(ctx, a.ID, "a.com", "UTC"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateSite(ctx, a.ID, "A.com", "UTC"); !errors.Is(err, ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
	idx, _ := s.DomainIndex(ctx)
	if len(idx) != 1 || idx["a.com"] == 0 {
		t.Fatalf("index: %v", idx)
	}
}

func TestPublicToken(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	a := mustAccount(t, s, "a@x.org", "user")
	site, _ := s.CreateSite(ctx, a.ID, "a.com", "UTC")
	if err := s.SetPublicToken(ctx, site.ID, "tok123"); err != nil {
		t.Fatal(err)
	}
	got, err := s.SiteByPublicToken(ctx, "tok123")
	if err != nil || got.ID != site.ID {
		t.Fatalf("got %+v, %v", got, err)
	}
	s.SetPublicToken(ctx, site.ID, "")
	if _, err := s.SiteByPublicToken(ctx, "tok123"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound after revoke, got %v", err)
	}
}

func TestSaltStableWithinDayAndPruned(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	d1 := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 12, 2, 3, 0, 0, 0, time.UTC)
	a, _ := s.SaltFor(ctx, d1)
	b, _ := s.SaltFor(ctx, d1.Add(5*time.Hour))
	c, _ := s.SaltFor(ctx, d2)
	if len(a) != 16 || string(a) != string(b) || string(a) == string(c) {
		t.Fatalf("salts: %x %x %x", a, b, c)
	}
	if err := s.PruneSalts(ctx, d2); err != nil {
		t.Fatal(err)
	}
	a2, _ := s.SaltFor(ctx, d1)
	if string(a2) == string(a) {
		t.Fatal("pruned salt must not come back")
	}
	c2, _ := s.SaltFor(ctx, d2)
	if string(c2) != string(c) {
		t.Fatal("unpruned salt changed")
	}
}

func TestDisabledAccountSessionInvalid(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	a := mustAccount(t, s, "a@x.org", "user")
	tok, _ := s.CreateSession(ctx, a.ID, "ua", time.Hour)
	s.SetDisabled(ctx, a.ID, true)
	if _, err := s.SessionAccount(ctx, tok); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestDeleteOtherSessionsKeepsOnlyTheNamedOne(t *testing.T) {
	m := newStore(t)
	ctx := context.Background()
	a, _ := m.CreateAccount(ctx, "a@x.org", "h", "user")
	b, _ := m.CreateAccount(ctx, "b@x.org", "h", "user")
	mk := func(id int64) string {
		tok, err := m.CreateSession(ctx, id, "ua", time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	keep, other1, other2, foreign := mk(a.ID), mk(a.ID), mk(a.ID), mk(b.ID)
	if err := m.DeleteOtherSessions(ctx, a.ID, keep); err != nil {
		t.Fatal(err)
	}
	if _, err := m.SessionAccount(ctx, keep); err != nil {
		t.Fatalf("kept session: %v", err)
	}
	for _, tok := range []string{other1, other2} {
		if _, err := m.SessionAccount(ctx, tok); !errors.Is(err, ErrNotFound) {
			t.Fatalf("other session still valid: %v", err)
		}
	}
	if _, err := m.SessionAccount(ctx, foreign); err != nil {
		t.Fatalf("another account's session was touched: %v", err)
	}
	if err := m.DeleteOtherSessions(ctx, a.ID, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := m.SessionAccount(ctx, keep); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty keepToken must drop every session: %v", err)
	}
}

func TestResetTokenIsSingleUseAndHashed(t *testing.T) {
	m := newStore(t)
	ctx := context.Background()
	a := mustAccount(t, m, "a@x.org", "user")
	tok, err := m.CreateReset(ctx, a.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	m.db.QueryRow(`SELECT COUNT(*) FROM password_resets WHERE token_hash=?`, tok).Scan(&n)
	if n != 0 {
		t.Fatal("token stored in clear")
	}
	id, err := m.ConsumeReset(ctx, tok)
	if err != nil || id != a.ID {
		t.Fatalf("%d %v", id, err)
	}
	if _, err := m.ConsumeReset(ctx, tok); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second use: %v", err)
	}
	if _, err := m.ConsumeReset(ctx, "made-up"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown token: %v", err)
	}
}

func TestResetTokenExpiredOrReplaced(t *testing.T) {
	m := newStore(t)
	ctx := context.Background()
	a := mustAccount(t, m, "a@x.org", "user")
	b := mustAccount(t, m, "b@x.org", "user")
	old, _ := m.CreateReset(ctx, a.ID, time.Hour)
	other, _ := m.CreateReset(ctx, b.ID, time.Hour)
	fresh, _ := m.CreateReset(ctx, a.ID, time.Hour)
	if _, err := m.ConsumeReset(ctx, old); !errors.Is(err, ErrNotFound) {
		t.Fatalf("replaced token must die: %v", err)
	}
	if _, err := m.ConsumeReset(ctx, other); err != nil {
		t.Fatalf("another account's token must survive: %v", err)
	}
	if _, err := m.ConsumeReset(ctx, fresh); err != nil {
		t.Fatal(err)
	}
	exp, _ := m.CreateReset(ctx, a.ID, -time.Minute)
	if _, err := m.ConsumeReset(ctx, exp); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired token: %v", err)
	}
}

func TestAccountByID(t *testing.T) {
	m := newStore(t)
	a := mustAccount(t, m, "a@x.org", "user")
	got, err := m.AccountByID(context.Background(), a.ID)
	if err != nil || got.Email != "a@x.org" {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := m.AccountByID(context.Background(), 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
}

func TestTwoFactorLifecycle(t *testing.T) {
	m := newStore(t)
	ctx := context.Background()
	a := mustAccount(t, m, "a@x.org", "user")
	if a2, _ := m.AccountByID(ctx, a.ID); a2.TwoFactor {
		t.Fatal("off by default")
	}
	if err := m.SetPendingTOTP(ctx, a.ID, "SECRET"); err != nil {
		t.Fatal(err)
	}
	if a2, _ := m.AccountByID(ctx, a.ID); a2.TwoFactor {
		t.Fatal("a pending secret must not enable 2FA")
	}
	if sec, enabled, _, err := m.TOTPState(ctx, a.ID); err != nil || sec != "SECRET" || enabled {
		t.Fatalf("%q %v %v", sec, enabled, err)
	}
	if err := m.EnableTOTP(ctx, a.ID, 42, []string{"h1", "h2"}); err != nil {
		t.Fatal(err)
	}
	if a2, _ := m.AccountByID(ctx, a.ID); !a2.TwoFactor {
		t.Fatal("enabled")
	}
	if a3, _, _ := m.AccountByEmail(ctx, "a@x.org"); !a3.TwoFactor {
		t.Fatal("AccountByEmail must report 2FA")
	}
	if ok, _ := m.AdvanceTOTPStep(ctx, a.ID, 42); ok {
		t.Fatal("same step must not advance")
	}
	if ok, _ := m.AdvanceTOTPStep(ctx, a.ID, 43); !ok {
		t.Fatal("newer step advances")
	}
	if ok, _ := m.UseRecoveryCode(ctx, a.ID, "h1"); !ok {
		t.Fatal("recovery code works once")
	}
	if ok, _ := m.UseRecoveryCode(ctx, a.ID, "h1"); ok {
		t.Fatal("recovery code is single use")
	}
	if n, _ := m.RecoveryCodesLeft(ctx, a.ID); n != 1 {
		t.Fatalf("left %d", n)
	}
	if err := m.ReplaceRecoveryCodes(ctx, a.ID, []string{"n1", "n2", "n3"}); err != nil {
		t.Fatal(err)
	}
	if ok, _ := m.UseRecoveryCode(ctx, a.ID, "h2"); ok {
		t.Fatal("old codes must die when regenerated")
	}
	if err := m.DisableTOTP(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if a2, _ := m.AccountByID(ctx, a.ID); a2.TwoFactor {
		t.Fatal("disabled")
	}
	if n, _ := m.RecoveryCodesLeft(ctx, a.ID); n != 0 {
		t.Fatalf("codes must be cleared: %d", n)
	}
}

func TestLoginTicketLimitsAttempts(t *testing.T) {
	m := newStore(t)
	ctx := context.Background()
	a := mustAccount(t, m, "a@x.org", "user")
	tok, err := m.CreateTicket(ctx, a.ID, 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		id, err := m.UseTicket(ctx, tok, 5)
		if err != nil || id != a.ID {
			t.Fatalf("try %d: %d %v", i, id, err)
		}
	}
	if _, err := m.UseTicket(ctx, tok, 5); !errors.Is(err, ErrNotFound) {
		t.Fatalf("sixth try: %v", err)
	}
	t2, _ := m.CreateTicket(ctx, a.ID, 5*time.Minute)
	if err := m.DeleteTicket(ctx, t2); err != nil {
		t.Fatal(err)
	}
	if _, err := m.UseTicket(ctx, t2, 5); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted ticket: %v", err)
	}
	t3, _ := m.CreateTicket(ctx, a.ID, -time.Minute)
	if _, err := m.UseTicket(ctx, t3, 5); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired ticket: %v", err)
	}
}

func TestPasskeyCRUD(t *testing.T) {
	m := newStore(t)
	ctx := context.Background()
	a := mustAccount(t, m, "a@x.org", "user")
	b := mustAccount(t, m, "b@x.org", "user")
	id, err := m.AddPasskey(ctx, a.ID, "Téléphone", []byte("cred-1"), []byte(`{"n":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.AddPasskey(ctx, b.ID, "dup", []byte("cred-1"), []byte(`{}`)); !errors.Is(err, ErrConflict) {
		t.Fatalf("a credential id is unique: %v", err)
	}
	list, _ := m.ListPasskeys(ctx, a.ID)
	if len(list) != 1 || list[0].Name != "Téléphone" || list[0].ID != id || list[0].LastUsedAt != 0 {
		t.Fatalf("%+v", list)
	}
	if other, _ := m.ListPasskeys(ctx, b.ID); len(other) != 0 {
		t.Fatal("another account's passkeys leaked")
	}
	pk, err := m.PasskeyByCredentialID(ctx, []byte("cred-1"))
	if err != nil || pk.AccountID != a.ID || string(pk.Data) != `{"n":1}` {
		t.Fatalf("%+v %v", pk, err)
	}
	if err := m.TouchPasskey(ctx, id, []byte(`{"n":2}`)); err != nil {
		t.Fatal(err)
	}
	if pk, _ := m.PasskeyByCredentialID(ctx, []byte("cred-1")); string(pk.Data) != `{"n":2}` || pk.LastUsedAt == 0 {
		t.Fatalf("%+v", pk)
	}
	if err := m.RenamePasskey(ctx, b.ID, id, "stolen"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("renaming someone else's passkey: %v", err)
	}
	if err := m.RenamePasskey(ctx, a.ID, id, "Clé USB"); err != nil {
		t.Fatal(err)
	}
	if err := m.DeletePasskey(ctx, b.ID, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleting someone else's passkey: %v", err)
	}
	if n, _ := m.CountPasskeys(ctx, a.ID); n != 1 {
		t.Fatalf("count %d", n)
	}
	if err := m.DeletePasskey(ctx, a.ID, id); err != nil {
		t.Fatal(err)
	}
	if _, err := m.PasskeyByCredentialID(ctx, []byte("cred-1")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
}

func TestPendingRegistrationIsSingleUseHashedAndReplaced(t *testing.T) {
	m := newStore(t)
	ctx := context.Background()
	t1, err := m.CreatePending(ctx, "a@x.org", "hash1", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	m.db.QueryRow(`SELECT COUNT(*) FROM pending_registrations WHERE token_hash=?`, t1).Scan(&n)
	if n != 0 {
		t.Fatal("token stored in clear")
	}
	t2, _ := m.CreatePending(ctx, "a@x.org", "hash2", time.Hour) // a new request replaces the old one
	if _, _, err := m.ConsumePending(ctx, t1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("replaced token still works: %v", err)
	}
	email, hash, err := m.ConsumePending(ctx, t2)
	if err != nil || email != "a@x.org" || hash != "hash2" {
		t.Fatalf("%q %q %v", email, hash, err)
	}
	if _, _, err := m.ConsumePending(ctx, t2); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second use: %v", err)
	}
	t3, _ := m.CreatePending(ctx, "b@x.org", "h", -time.Minute)
	if _, _, err := m.ConsumePending(ctx, t3); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired token accepted: %v", err)
	}
}
