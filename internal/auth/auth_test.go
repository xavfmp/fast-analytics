package auth

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"fastanalytics/internal/store/meta"
)

const pw = "correct horse battery"

func newSvc(t *testing.T, mode string) (*Service, *meta.Store) {
	t.Helper()
	m, err := meta.Open(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	return &Service{Meta: m, Registration: mode, now: time.Now}, m
}

// seeded returns a service that already has its admin, as after a normal setup.
func seeded(t *testing.T, mode string) (*Service, *meta.Store) {
	t.Helper()
	s, m := newSvc(t, mode)
	if _, err := s.Setup(context.Background(), "root@x.org", pw); err != nil {
		t.Fatal(err)
	}
	return s, m
}

func TestPasswordRoundTrip(t *testing.T) {
	h, err := HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}
	h2, _ := HashPassword(pw)
	if h == h2 {
		t.Fatal("salt must differ")
	}
	if !VerifyPassword(h, pw) || VerifyPassword(h, pw+"x") || VerifyPassword("garbage", pw) || VerifyPassword("", pw) {
		t.Fatal("verification wrong")
	}
}

func TestSetupOnlyWhenNoAccounts(t *testing.T) {
	s, _ := newSvc(t, "invite")
	ctx := context.Background()
	a, err := s.Setup(ctx, "root@x.org", pw)
	if err != nil || a.Role != "admin" {
		t.Fatalf("%+v %v", a, err)
	}
	if _, err := s.Setup(ctx, "other@x.org", pw); !errors.Is(err, ErrSetupDone) {
		t.Fatalf("want ErrSetupDone, got %v", err)
	}
}

func TestRegisterBeforeSetupRequiresSetup(t *testing.T) {
	s, _ := newSvc(t, "open")
	if _, err := s.Register(context.Background(), "a@x.org", pw, ""); !errors.Is(err, ErrSetupRequired) {
		t.Fatalf("got %v", err)
	}
}

func TestInputValidation(t *testing.T) {
	s, _ := seeded(t, "open")
	ctx := context.Background()
	if _, err := s.Register(ctx, "not-an-email", pw, ""); !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("got %v", err)
	}
	if _, err := s.Register(ctx, "a@x.org", "short", ""); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("got %v", err)
	}
}

func TestRegisterInviteMode(t *testing.T) {
	s, m := newSvc(t, "invite")
	ctx := context.Background()
	admin, _ := s.Setup(ctx, "root@x.org", pw)
	if _, err := s.Register(ctx, "a@x.org", pw, ""); !errors.Is(err, ErrInvalidInvite) {
		t.Fatalf("no invite: %v", err)
	}
	tok, _ := m.CreateInvite(ctx, admin.ID, "user", time.Hour)
	a, err := s.Register(ctx, "a@x.org", pw, tok)
	if err != nil || a.Role != "user" {
		t.Fatalf("%+v %v", a, err)
	}
	if _, err := s.Register(ctx, "b@x.org", pw, tok); !errors.Is(err, ErrInvalidInvite) {
		t.Fatalf("reused invite: %v", err)
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	s, _ := seeded(t, "open")
	ctx := context.Background()
	s.Register(ctx, "a@x.org", pw, "")
	if _, err := s.Register(ctx, "A@x.org", pw, ""); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("got %v", err)
	}
}

func TestRegisterClosedMode(t *testing.T) {
	s, m := newSvc(t, "closed")
	ctx := context.Background()
	admin, _ := s.Setup(ctx, "root@x.org", pw)
	tok, _ := m.CreateInvite(ctx, admin.ID, "user", time.Hour)
	if _, err := s.Register(ctx, "a@x.org", pw, tok); !errors.Is(err, ErrRegistrationClosed) {
		t.Fatalf("got %v", err)
	}
}

func TestRegisterOpenMode(t *testing.T) {
	s, _ := seeded(t, "open")
	a, err := s.Register(context.Background(), "a@x.org", pw, "")
	if err != nil || a.Role != "user" {
		t.Fatalf("%+v %v", a, err)
	}
}

func TestLoginOK(t *testing.T) {
	s, _ := seeded(t, "open")
	ctx := context.Background()
	s.Register(ctx, "a@x.org", pw, "")
	tok, acc, err := s.Login(ctx, "A@x.org", pw, "ua", "1.2.3.4")
	if err != nil || tok == "" || acc.Email != "a@x.org" {
		t.Fatalf("%q %+v %v", tok, acc, err)
	}
}

func TestLoginWrongPasswordIncrementsDelay(t *testing.T) {
	s, _ := seeded(t, "open")
	ctx := context.Background()
	s.Register(ctx, "a@x.org", pw, "")
	now := time.Unix(10000, 0)
	s.now = func() time.Time { return now }
	for i := 0; i < 3; i++ {
		if _, _, err := s.Login(ctx, "a@x.org", "wrong-password", "ua", "1.2.3.4"); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	if _, _, err := s.Login(ctx, "a@x.org", pw, "ua", "1.2.3.4"); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("right password during lockout: %v", err)
	}
	now = now.Add(5 * time.Second)
	if _, _, err := s.Login(ctx, "a@x.org", pw, "ua", "1.2.3.4"); err != nil {
		t.Fatalf("after lockout: %v", err)
	}
}

func TestLoginUnknownEmailSameError(t *testing.T) {
	s, _ := seeded(t, "open")
	if _, _, err := s.Login(context.Background(), "ghost@x.org", pw, "ua", "1.2.3.4"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("got %v", err)
	}
}

func TestDisabledAccountCannotLogin(t *testing.T) {
	s, m := seeded(t, "open")
	ctx := context.Background()
	a, _ := s.Register(ctx, "a@x.org", pw, "")
	m.SetDisabled(ctx, a.ID, true)
	if _, _, err := s.Login(ctx, "a@x.org", pw, "ua", "1.2.3.4"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("got %v", err)
	}
}

const newPw = "a brand new passphrase"

func TestChangePasswordReplacesHashAndDropsOtherSessions(t *testing.T) {
	s, m := seeded(t, "open")
	ctx := context.Background()
	acc, _ := s.Register(ctx, "a@x.org", pw, "")
	tokA, _, _ := s.Login(ctx, "a@x.org", pw, "ua", "1.1.1.1")
	tokB, _, _ := s.Login(ctx, "a@x.org", pw, "ua", "1.1.1.2")
	if err := s.ChangePassword(ctx, acc, pw, newPw, tokA); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Login(ctx, "a@x.org", pw, "ua", "2.2.2.2"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("old password still works: %v", err)
	}
	if _, _, err := s.Login(ctx, "a@x.org", newPw, "ua", "2.2.2.3"); err != nil {
		t.Fatalf("new password: %v", err)
	}
	if _, err := m.SessionAccount(ctx, tokA); err != nil {
		t.Fatalf("current session must survive: %v", err)
	}
	if _, err := m.SessionAccount(ctx, tokB); err == nil {
		t.Fatal("other session must be dropped")
	}
}

func TestChangePasswordRejectsWrongCurrentAndCountsFailures(t *testing.T) {
	s, _ := seeded(t, "open")
	ctx := context.Background()
	acc, _ := s.Register(ctx, "a@x.org", pw, "")
	now := time.Unix(20000, 0)
	s.now = func() time.Time { return now }
	for i := 0; i < 3; i++ {
		if err := s.ChangePassword(ctx, acc, "wrong-password", newPw, ""); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	if err := s.ChangePassword(ctx, acc, pw, newPw, ""); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("right password during lockout: %v", err)
	}
	now = now.Add(time.Minute)
	if _, _, err := s.Login(ctx, "a@x.org", pw, "ua", "3.3.3.3"); err != nil {
		t.Fatalf("password must be unchanged: %v", err)
	}
}

func TestChangePasswordRejectsWeakAndSame(t *testing.T) {
	s, _ := seeded(t, "open")
	ctx := context.Background()
	acc, _ := s.Register(ctx, "a@x.org", pw, "")
	for name, tc := range map[string]struct {
		next string
		want error
	}{
		"nine characters":     {"123456789", ErrWeakPassword},
		"257 characters":      {strings.Repeat("x", 257), ErrWeakPassword},
		"same as the current": {pw, ErrSamePassword},
	} {
		if err := s.ChangePassword(ctx, acc, pw, tc.next, ""); !errors.Is(err, tc.want) {
			t.Fatalf("%s: got %v want %v", name, err, tc.want)
		}
	}
	if _, _, err := s.Login(ctx, "a@x.org", pw, "ua", "4.4.4.4"); err != nil {
		t.Fatalf("password must be unchanged: %v", err)
	}
}

type sentMail struct{ to, subject, body string }

type fakeMailer struct{ sent []sentMail }

func (f *fakeMailer) Send(_ context.Context, to, subject, body string) error {
	f.sent = append(f.sent, sentMail{to, subject, body})
	return nil
}

// withMail wires a synchronous fake mailer into the service.
func withMail(s *Service) *fakeMailer {
	f := &fakeMailer{}
	s.Mail, s.BaseURL = f, "http://x.test/"
	s.bg = func(fn func()) { fn() }
	return f
}

var tokenRe = regexp.MustCompile(`#/reset\?token=([A-Za-z0-9_-]+)`)

func tokenFrom(t *testing.T, m sentMail) string {
	t.Helper()
	g := tokenRe.FindStringSubmatch(m.body)
	if g == nil {
		t.Fatalf("no reset link in %q", m.body)
	}
	return g[1]
}

func TestRequestResetSendsLinkOnlyToActiveAccounts(t *testing.T) {
	s, m := seeded(t, "open")
	f := withMail(s)
	ctx := context.Background()
	s.Register(ctx, "a@x.org", pw, "")
	d, _ := s.Register(ctx, "off@x.org", pw, "")
	m.SetDisabled(ctx, d.ID, true)
	s.RequestReset(ctx, "ghost@x.org", "1.1.1.1")
	s.RequestReset(ctx, "off@x.org", "1.1.1.1")
	if len(f.sent) != 0 {
		t.Fatalf("unknown or disabled accounts must get nothing: %+v", f.sent)
	}
	s.RequestReset(ctx, " A@x.org ", "1.1.1.1")
	if len(f.sent) != 1 || f.sent[0].to != "a@x.org" || !strings.Contains(f.sent[0].body, "http://x.test/#/reset?token=") {
		t.Fatalf("%+v", f.sent)
	}
}

func TestRequestResetRateLimits(t *testing.T) {
	s, _ := seeded(t, "open")
	f := withMail(s)
	ctx := context.Background()
	s.Register(ctx, "a@x.org", pw, "")
	s.Register(ctx, "b@x.org", pw, "")
	now := time.Unix(50000, 0)
	s.now = func() time.Time { return now }
	for i := 0; i < 5; i++ {
		s.RequestReset(ctx, "a@x.org", "9.9.9.9")
	}
	if len(f.sent) != 3 {
		t.Fatalf("per-address limit: %d sent", len(f.sent))
	}
	now = now.Add(61 * time.Minute)
	s.RequestReset(ctx, "a@x.org", "9.9.9.9")
	if len(f.sent) != 4 {
		t.Fatalf("limit must reopen after an hour: %d", len(f.sent))
	}
	f.sent = nil
	for i := 0; i < 10; i++ {
		s.RequestReset(ctx, fmt.Sprintf("nobody%d@x.org", i), "8.8.8.8")
	}
	s.RequestReset(ctx, "b@x.org", "8.8.8.8")
	if len(f.sent) != 0 {
		t.Fatalf("per-IP limit: %+v", f.sent)
	}
	s.RequestReset(ctx, "b@x.org", "7.7.7.7")
	if len(f.sent) != 1 {
		t.Fatalf("another IP is unaffected: %d", len(f.sent))
	}
}

func TestResetWithTokenChangesPasswordDropsSessionsAndNotifies(t *testing.T) {
	s, m := seeded(t, "open")
	f := withMail(s)
	ctx := context.Background()
	acc, _ := s.Register(ctx, "a@x.org", pw, "")
	sess, _, _ := s.Login(ctx, "a@x.org", pw, "ua", "1.1.1.1")
	s.RequestReset(ctx, "a@x.org", "1.1.1.1")
	tok := tokenFrom(t, f.sent[0])
	if err := s.ResetWithToken(ctx, tok, newPw); err != nil {
		t.Fatal(err)
	}
	if _, err := m.SessionAccount(ctx, sess); err == nil {
		t.Fatal("every session must end")
	}
	if _, _, err := s.Login(ctx, "a@x.org", pw, "ua", "2.2.2.2"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("old password: %v", err)
	}
	if _, _, err := s.Login(ctx, "a@x.org", newPw, "ua", "2.2.2.3"); err != nil {
		t.Fatalf("new password: %v", err)
	}
	if len(f.sent) != 2 || f.sent[1].to != acc.Email || strings.Contains(f.sent[1].body, "token=") {
		t.Fatalf("a notification without link must follow: %+v", f.sent)
	}
	if err := s.ResetWithToken(ctx, tok, "yet another passphrase"); !errors.Is(err, ErrInvalidResetToken) {
		t.Fatalf("token reuse: %v", err)
	}
}

func TestResetWithTokenWeakPasswordKeepsTokenUsable(t *testing.T) {
	s, _ := seeded(t, "open")
	f := withMail(s)
	ctx := context.Background()
	s.Register(ctx, "a@x.org", pw, "")
	s.RequestReset(ctx, "a@x.org", "1.1.1.1")
	tok := tokenFrom(t, f.sent[0])
	if err := s.ResetWithToken(ctx, tok, "short"); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("%v", err)
	}
	if err := s.ResetWithToken(ctx, tok, newPw); err != nil {
		t.Fatalf("token must survive a rejected password: %v", err)
	}
	if err := s.ResetWithToken(ctx, "made-up", newPw); !errors.Is(err, ErrInvalidResetToken) {
		t.Fatalf("%v", err)
	}
}

func TestChangePasswordNotifiesByMail(t *testing.T) {
	s, _ := seeded(t, "open")
	f := withMail(s)
	ctx := context.Background()
	acc, _ := s.Register(ctx, "a@x.org", pw, "")
	if err := s.ChangePassword(ctx, acc, pw, newPw, ""); err != nil {
		t.Fatal(err)
	}
	if len(f.sent) != 1 || f.sent[0].to != "a@x.org" {
		t.Fatalf("%+v", f.sent)
	}
}

// twoFactorUser registers an account and enables 2FA; it returns the account,
// the secret, and a function giving the code for the current fake time.
func twoFactorUser(t *testing.T, s *Service, now *time.Time) (meta.Account, string, []string) {
	t.Helper()
	ctx := context.Background()
	acc, err := s.Register(ctx, "a@x.org", pw, "")
	if err != nil {
		t.Fatal(err)
	}
	secret, uri, err := s.TwoFactorSetup(ctx, acc)
	if err != nil || secret == "" || !strings.HasPrefix(uri, "otpauth://totp/") {
		t.Fatalf("%q %q %v", secret, uri, err)
	}
	codes, err := s.TwoFactorEnable(ctx, acc, codeAt(secret, *now))
	if err != nil || len(codes) != 10 {
		t.Fatalf("enable: %v %v", codes, err)
	}
	acc.TwoFactor = true
	return acc, secret, codes
}

func codeAt(secret string, t time.Time) string {
	c, _ := totpCode(secret, t.Unix()/30, 6)
	return c
}

func TestTwoFactorLoginFlow(t *testing.T) {
	s, _ := seeded(t, "open")
	ctx := context.Background()
	now := time.Unix(1700000000, 0)
	s.now = func() time.Time { return now }
	acc, secret, _ := twoFactorUser(t, s, &now)

	tok, a, err := s.Login(ctx, "a@x.org", pw, "ua", "1.1.1.1")
	if !errors.Is(err, ErrTwoFactorRequired) || tok != "" || a.ID != acc.ID {
		t.Fatalf("password alone must not open a session: %q %v", tok, err)
	}
	ticket, err := s.NewTicket(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.LoginTwoFactor(ctx, ticket, "000000", "ua", "1.1.1.1"); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("wrong code: %v", err)
	}
	now = now.Add(30 * time.Second) // the enabling code used the previous step
	sess, got, err := s.LoginTwoFactor(ctx, ticket, codeAt(secret, now), "ua", "1.1.1.1")
	if err != nil || sess == "" || got.ID != acc.ID {
		t.Fatalf("%q %v", sess, err)
	}
	if _, _, err := s.LoginTwoFactor(ctx, ticket, codeAt(secret, now), "ua", "1.1.1.1"); !errors.Is(err, ErrTicketExpired) {
		t.Fatalf("a ticket is single use: %v", err)
	}
	// the same code must not work for a fresh login (replay)
	_, a, _ = s.Login(ctx, "a@x.org", pw, "ua", "1.1.1.1")
	t2, _ := s.NewTicket(ctx, a)
	if _, _, err := s.LoginTwoFactor(ctx, t2, codeAt(secret, now), "ua", "1.1.1.1"); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("replayed code: %v", err)
	}
}

func TestTwoFactorTicketDiesAfterFiveWrongCodes(t *testing.T) {
	s, _ := seeded(t, "open")
	ctx := context.Background()
	now := time.Unix(1700000000, 0)
	s.now = func() time.Time { return now }
	_, secret, _ := twoFactorUser(t, s, &now)
	_, a, _ := s.Login(ctx, "a@x.org", pw, "ua", "1.1.1.1")
	ticket, _ := s.NewTicket(ctx, a)
	for i := 0; i < 5; i++ {
		if _, _, err := s.LoginTwoFactor(ctx, ticket, "000000", "ua", "1.1.1.1"); !errors.Is(err, ErrInvalidCode) {
			t.Fatalf("try %d: %v", i, err)
		}
	}
	now = now.Add(30 * time.Second)
	if _, _, err := s.LoginTwoFactor(ctx, ticket, codeAt(secret, now), "ua", "1.1.1.1"); !errors.Is(err, ErrTicketExpired) {
		t.Fatalf("even the right code must fail now: %v", err)
	}
}

func TestTwoFactorRecoveryCodeWorksOnce(t *testing.T) {
	s, _ := seeded(t, "open")
	ctx := context.Background()
	now := time.Unix(1700000000, 0)
	s.now = func() time.Time { return now }
	_, _, codes := twoFactorUser(t, s, &now)
	login := func(code string) error {
		_, a, _ := s.Login(ctx, "a@x.org", pw, "ua", "1.1.1.1")
		tk, _ := s.NewTicket(ctx, a)
		_, _, err := s.LoginTwoFactor(ctx, tk, code, "ua", "1.1.1.1")
		return err
	}
	typed := " " + strings.ToLower(codes[0]) + " " // lower case and spaces are tolerated
	if err := login(typed); err != nil {
		t.Fatalf("recovery code: %v", err)
	}
	if err := login(codes[0]); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("second use: %v", err)
	}
	if err := login(codes[1]); err != nil {
		t.Fatalf("another code: %v", err)
	}
}

func TestTwoFactorSetupAndEnableRules(t *testing.T) {
	s, _ := seeded(t, "open")
	ctx := context.Background()
	now := time.Unix(1700000000, 0)
	s.now = func() time.Time { return now }
	acc, _ := s.Register(ctx, "a@x.org", pw, "")
	if _, err := s.TwoFactorEnable(ctx, acc, "123456"); !errors.Is(err, ErrTwoFactorState) {
		t.Fatalf("enable without setup: %v", err)
	}
	secret, _, _ := s.TwoFactorSetup(ctx, acc)
	if _, err := s.TwoFactorEnable(ctx, acc, "000000"); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("wrong code: %v", err)
	}
	if a, _, _ := s.Meta.AccountByEmail(ctx, "a@x.org"); a.TwoFactor {
		t.Fatal("a wrong code must not enable 2FA")
	}
	if _, err := s.TwoFactorEnable(ctx, acc, codeAt(secret, now)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.TwoFactorSetup(ctx, acc); !errors.Is(err, ErrTwoFactorState) {
		t.Fatalf("setup while enabled: %v", err)
	}
}

func TestTwoFactorDisableNeedsPasswordAndCode(t *testing.T) {
	s, _ := seeded(t, "open")
	ctx := context.Background()
	now := time.Unix(1700000000, 0)
	s.now = func() time.Time { return now }
	acc, secret, codes := twoFactorUser(t, s, &now)
	now = now.Add(30 * time.Second)
	if err := s.TwoFactorDisable(ctx, acc, "wrong-password", codeAt(secret, now)); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password: %v", err)
	}
	if err := s.TwoFactorDisable(ctx, acc, pw, "000000"); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("wrong code: %v", err)
	}
	if a, _, _ := s.Meta.AccountByEmail(ctx, "a@x.org"); !a.TwoFactor {
		t.Fatal("must still be enabled")
	}
	if err := s.TwoFactorDisable(ctx, acc, pw, codes[0]); err != nil { // a recovery code is accepted
		t.Fatal(err)
	}
	if tok, _, err := s.Login(ctx, "a@x.org", pw, "ua", "1.1.1.1"); err != nil || tok == "" {
		t.Fatalf("login without 2FA again: %v", err)
	}
}

func TestRegenerateRecoveryCodes(t *testing.T) {
	s, _ := seeded(t, "open")
	ctx := context.Background()
	now := time.Unix(1700000000, 0)
	s.now = func() time.Time { return now }
	acc, _, old := twoFactorUser(t, s, &now)
	if _, err := s.RegenerateRecovery(ctx, acc, "wrong-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("%v", err)
	}
	fresh, err := s.RegenerateRecovery(ctx, acc, pw)
	if err != nil || len(fresh) != 10 {
		t.Fatalf("%v %v", fresh, err)
	}
	_, a, _ := s.Login(ctx, "a@x.org", pw, "ua", "1.1.1.1")
	tk, _ := s.NewTicket(ctx, a)
	if _, _, err := s.LoginTwoFactor(ctx, tk, old[0], "ua", "1.1.1.1"); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("old code must be dead: %v", err)
	}
	if _, _, err := s.LoginTwoFactor(ctx, tk, fresh[0], "ua", "1.1.1.1"); err != nil {
		t.Fatalf("new code: %v", err)
	}
}

func TestDisposableEmail(t *testing.T) {
	for _, e := range []string{"a@yopmail.com", "a@YOPMAIL.fr", "x@mailinator.com", "x@sub.mailinator.com", "a@guerrillamail.com"} {
		if !IsDisposable(e) {
			t.Errorf("%s should be disposable", e)
		}
	}
	for _, e := range []string{"a@gmail.com", "a@xj1.fr", "a@notyopmail.com", "a@yopmail.com.example.org", "bad"} {
		if IsDisposable(e) {
			t.Errorf("%s should not be disposable", e)
		}
	}
}

var verifyRe = regexp.MustCompile(`#/verify\?token=([A-Za-z0-9_-]+)`)

func openMailEnv(t *testing.T) (*Service, *fakeMailer) {
	s, _ := newSvc(t, "open")
	f := withMail(s)
	if _, err := s.Setup(context.Background(), "root@x.org", "correct horse 1"); err != nil {
		t.Fatal(err)
	}
	return s, f
}

func TestOpenRegistrationNeedsEmailConfirmation(t *testing.T) {
	s, f := openMailEnv(t)
	ctx := context.Background()
	if !s.NeedsVerification() {
		t.Fatal("open + mail must require verification")
	}
	if err := s.RequestRegistration(ctx, "New@X.org", "correct horse 2", "1.1.1.1"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Meta.AccountByEmail(ctx, "new@x.org"); err == nil {
		t.Fatal("account created before confirmation")
	}
	if len(f.sent) != 1 || f.sent[0].to != "new@x.org" {
		t.Fatalf("%+v", f.sent)
	}
	g := verifyRe.FindStringSubmatch(f.sent[0].body)
	if g == nil {
		t.Fatalf("no link in %q", f.sent[0].body)
	}
	acc, err := s.VerifyRegistration(ctx, g[1])
	if err != nil || acc.Email != "new@x.org" || acc.Role != "user" {
		t.Fatalf("%+v %v", acc, err)
	}
	if _, _, err := s.Login(ctx, "new@x.org", "correct horse 2", "ua", "1.1.1.1"); err != nil {
		t.Fatalf("cannot log in with the chosen password: %v", err)
	}
	if _, err := s.VerifyRegistration(ctx, g[1]); err == nil {
		t.Fatal("link reusable")
	}
}

func TestRegistrationRefusesDisposableAndBadInput(t *testing.T) {
	s, f := openMailEnv(t)
	ctx := context.Background()
	if err := s.RequestRegistration(ctx, "x@yopmail.com", "correct horse 2", "1.1.1.1"); !errors.Is(err, ErrDisposableEmail) {
		t.Fatalf("%v", err)
	}
	if err := s.RequestRegistration(ctx, "nope", "correct horse 2", "1.1.1.1"); !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("%v", err)
	}
	if err := s.RequestRegistration(ctx, "ok@x.org", "short", "1.1.1.1"); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("%v", err)
	}
	if len(f.sent) != 0 {
		t.Fatalf("mail sent for refused input: %+v", f.sent)
	}
}

func TestRegistrationDoesNotRevealExistingAddress(t *testing.T) {
	s, f := openMailEnv(t)
	ctx := context.Background()
	if err := s.RequestRegistration(ctx, "root@x.org", "correct horse 2", "1.1.1.1"); err != nil {
		t.Fatalf("existing address must look like success: %v", err)
	}
	if len(f.sent) != 1 || verifyRe.MatchString(f.sent[0].body) {
		t.Fatalf("existing address must get a notice without a link: %+v", f.sent)
	}
}

func TestRegistrationRateLimitAndLinkExpiry(t *testing.T) {
	s, _ := openMailEnv(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if err := s.RequestRegistration(ctx, "r@x.org", "correct horse 2", "1.1.1.1"); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.RequestRegistration(ctx, "r@x.org", "correct horse 2", "1.1.1.1"); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("%v", err)
	}
	if _, err := s.VerifyRegistration(ctx, "garbage"); !errors.Is(err, ErrInvalidVerifyToken) {
		t.Fatalf("%v", err)
	}
}

func TestVerifyFailsWhenRegistrationClosedMeanwhile(t *testing.T) {
	s, f := openMailEnv(t)
	ctx := context.Background()
	s.RequestRegistration(ctx, "c@x.org", "correct horse 2", "1.1.1.1")
	s.Registration = "closed"
	if _, err := s.VerifyRegistration(ctx, verifyRe.FindStringSubmatch(f.sent[0].body)[1]); !errors.Is(err, ErrRegistrationClosed) {
		t.Fatalf("%v", err)
	}
}

func TestInviteModeNeverNeedsVerification(t *testing.T) {
	s, _ := newSvc(t, "invite")
	withMail(s)
	if s.NeedsVerification() {
		t.Fatal("invite mode trusts the invitation")
	}
}
