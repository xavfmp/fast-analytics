package auth

import (
	"context"
	"errors"
	"log"
	"net/mail"
	"strings"
	"sync"
	"time"

	"fastanalytics/internal/store/meta"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrTooManyAttempts    = errors.New("too many failed attempts, try again later")
	ErrSetupDone          = errors.New("setup already done")
	ErrSetupRequired      = errors.New("setup required: create the first account first")
	ErrRegistrationClosed = errors.New("registration is closed")
	ErrInvalidInvite      = errors.New("invalid or expired invitation")
	ErrInvalidEmail       = errors.New("invalid email address")
	ErrWeakPassword       = errors.New("password must be 10 to 256 characters")
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidResetToken  = errors.New("invalid or expired reset link")
	ErrSamePassword       = errors.New("new password must differ from the current one")
	ErrDisposableEmail    = errors.New("disposable email addresses are not accepted")
	ErrInvalidVerifyToken = errors.New("invalid or expired confirmation link")
)

const (
	sessionTTL = 30 * 24 * time.Hour
	failFree   = 3 // failures tolerated before lockouts start
	maxLock    = 15 * time.Minute
)

type failState struct {
	n     int
	until time.Time
	last  time.Time
}

type Service struct {
	Meta         *meta.Store
	Registration string // invite | open | closed
	Mail         Mailer // nil disables e-mail
	BaseURL      string // public URL used in e-mailed links

	now     func() time.Time // test hook; defaults to time.Now
	bg      func(func())     // test hook: runs mail delivery; defaults to a goroutine
	hits    map[string][]time.Time
	mu      sync.Mutex
	fails   map[string]*failState
	setupMu sync.Mutex
}

func (s *Service) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

func normEmail(e string) (string, error) {
	e = strings.ToLower(strings.TrimSpace(e))
	a, err := mail.ParseAddress(e)
	if err != nil || a.Address != e || len(e) > 254 || !strings.Contains(e, "@") {
		return "", ErrInvalidEmail
	}
	return e, nil
}

func checkPassword(pw string) error {
	if len(pw) < 10 || len(pw) > 256 {
		return ErrWeakPassword
	}
	return nil
}

// CreateAccount validates and creates an account with the given role.
func (s *Service) CreateAccount(ctx context.Context, email, pw, role string) (meta.Account, error) {
	e, err := normEmail(email)
	if err != nil {
		return meta.Account{}, err
	}
	if err := checkPassword(pw); err != nil {
		return meta.Account{}, err
	}
	h, err := HashPassword(pw)
	if err != nil {
		return meta.Account{}, err
	}
	a, err := s.Meta.CreateAccount(ctx, e, h, role)
	if errors.Is(err, meta.ErrConflict) {
		return a, ErrEmailTaken
	}
	return a, err
}

// ResetPassword sets a new password for the account.
func (s *Service) ResetPassword(ctx context.Context, id int64, pw string) error {
	if err := checkPassword(pw); err != nil {
		return err
	}
	h, err := HashPassword(pw)
	if err != nil {
		return err
	}
	return s.Meta.SetPasswordHash(ctx, id, h)
}

// ChangePassword replaces the password after checking the current one. Wrong
// current passwords count towards a per-account lockout. Every other session of
// the account ends; the one whose clear-text token is keepToken survives.
func (s *Service) ChangePassword(ctx context.Context, acc meta.Account, current, next, keepToken string) error {
	if err := s.verifyPassword(ctx, acc, current); err != nil {
		return err
	}
	if err := checkPassword(next); err != nil {
		return err
	}
	if next == current {
		return ErrSamePassword
	}
	h, err := HashPassword(next)
	if err != nil {
		return err
	}
	if err := s.Meta.SetPasswordHash(ctx, acc.ID, h); err != nil {
		return err
	}
	if err := s.Meta.DeleteOtherSessions(ctx, acc.ID, keepToken); err != nil {
		return err
	}
	s.notifyChanged(acc.Email)
	return nil
}

// Mailer delivers one plain-text message.
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

const (
	resetTTL        = time.Hour
	resetPerAddress = 3
	resetPerIP      = 10
	verifyTTL       = 24 * time.Hour
)

// allow records one hit on key and reports whether it stays within limit
// per hour.
func (s *Service) allow(key string, limit int, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hits == nil {
		s.hits = map[string][]time.Time{}
	}
	if len(s.hits) > 10000 {
		for k, v := range s.hits {
			if len(v) == 0 || now.Sub(v[len(v)-1]) > time.Hour {
				delete(s.hits, k)
			}
		}
	}
	recent := s.hits[key][:0:0]
	for _, t := range s.hits[key] {
		if now.Sub(t) < time.Hour {
			recent = append(recent, t)
		}
	}
	if len(recent) >= limit {
		s.hits[key] = recent
		return false
	}
	s.hits[key] = append(recent, now)
	return true
}

func (s *Service) deliver(to, subject, body string) {
	if s.Mail == nil {
		return
	}
	send := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := s.Mail.Send(ctx, to, subject, body); err != nil {
			log.Printf("mail: sending %q failed: %v", subject, err)
		}
	}
	if s.bg != nil {
		s.bg(send)
		return
	}
	go send()
}

func (s *Service) notifyChanged(email string) {
	s.deliver(email, "Votre mot de passe a été modifié",
		"Le mot de passe de votre compte fastanalytics vient d'être modifié.\n\n"+
			"Si ce n'est pas vous, utilisez « Mot de passe oublié ? » sur la page de connexion sans attendre, "+
			"ou contactez l'administrateur de l'instance.\n")
}

// RequestReset e-mails a reset link when the address belongs to an active
// account. It reports nothing about the outcome, so callers cannot learn
// whether an address is registered. Requests are limited per address and per IP.
func (s *Service) RequestReset(ctx context.Context, email, ip string) {
	if s.Mail == nil {
		return
	}
	e := strings.ToLower(strings.TrimSpace(email))
	now := s.clock()
	okE := s.allow("re:"+e, resetPerAddress, now)
	okI := s.allow("ri:"+ip, resetPerIP, now)
	if !okE || !okI {
		return
	}
	acc, _, err := s.Meta.AccountByEmail(ctx, e)
	if err != nil || acc.Disabled {
		return
	}
	tok, err := s.Meta.CreateReset(ctx, acc.ID, resetTTL)
	if err != nil {
		log.Printf("password reset: %v", err)
		return
	}
	link := strings.TrimRight(s.BaseURL, "/") + "/#/reset?token=" + tok
	s.deliver(acc.Email, "Réinitialisation de votre mot de passe",
		"Une réinitialisation du mot de passe de votre compte fastanalytics a été demandée.\n\n"+
			"Ouvrez ce lien pour choisir un nouveau mot de passe (valable 1 heure, utilisable une seule fois) :\n"+link+"\n\n"+
			"Si vous n'êtes pas à l'origine de cette demande, ignorez ce message : votre mot de passe reste inchangé.\n")
}

// ResetWithToken sets a new password using a token from RequestReset. The
// token is only spent once the new password has been accepted; every session
// of the account ends.
func (s *Service) ResetWithToken(ctx context.Context, token, pw string) error {
	if err := checkPassword(pw); err != nil {
		return err
	}
	id, err := s.Meta.ConsumeReset(ctx, token)
	if err != nil {
		return ErrInvalidResetToken
	}
	h, err := HashPassword(pw)
	if err != nil {
		return err
	}
	if err := s.Meta.SetPasswordHash(ctx, id, h); err != nil {
		return err
	}
	if err := s.Meta.DeleteOtherSessions(ctx, id, ""); err != nil {
		return err
	}
	if acc, err := s.Meta.AccountByID(ctx, id); err == nil {
		s.notifyChanged(acc.Email)
	}
	return nil
}

// Setup creates the first (admin) account; it only works while no account exists.
func (s *Service) Setup(ctx context.Context, email, pw string) (meta.Account, error) {
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	n, err := s.Meta.CountAccounts(ctx)
	if err != nil {
		return meta.Account{}, err
	}
	if n > 0 {
		return meta.Account{}, ErrSetupDone
	}
	return s.CreateAccount(ctx, email, pw, "admin")
}

// Register creates a user account according to the registration mode.
func (s *Service) Register(ctx context.Context, email, pw, invite string) (meta.Account, error) {
	n, err := s.Meta.CountAccounts(ctx)
	if err != nil {
		return meta.Account{}, err
	}
	if n == 0 {
		return meta.Account{}, ErrSetupRequired
	}
	if s.Registration == "open" && IsDisposable(email) {
		return meta.Account{}, ErrDisposableEmail
	}
	role := "user"
	switch s.Registration {
	case "closed":
		return meta.Account{}, ErrRegistrationClosed
	case "invite":
		if invite == "" {
			return meta.Account{}, ErrInvalidInvite
		}
		if role, err = s.Meta.InviteRole(ctx, invite); err != nil {
			return meta.Account{}, ErrInvalidInvite
		}
	}
	a, err := s.CreateAccount(ctx, email, pw, role)
	if err != nil {
		return a, err
	}
	if s.Registration == "invite" {
		if err := s.Meta.ConsumeInvite(ctx, invite, a.ID); err != nil { // lost a race for the invite
			s.Meta.SetDisabled(ctx, a.ID, true)
			return meta.Account{}, ErrInvalidInvite
		}
	}
	return a, nil
}

// NeedsVerification reports whether new sign-ups must confirm their address by
// e-mail first: only on open registration, and only when mail can be sent.
// Invited sign-ups are trusted through their invitation.
func (s *Service) NeedsVerification() bool { return s.Registration == "open" && s.Mail != nil }

// RequestRegistration validates a sign-up and e-mails a confirmation link; the
// account only exists once the link is opened. An address that already has an
// account gets a notice instead, and the caller sees the same success, so the
// response never reveals whether an address is registered.
func (s *Service) RequestRegistration(ctx context.Context, email, pw, ip string) error {
	if n, err := s.Meta.CountAccounts(ctx); err != nil {
		return err
	} else if n == 0 {
		return ErrSetupRequired
	}
	if s.Registration != "open" {
		return ErrRegistrationClosed
	}
	e, err := normEmail(email)
	if err != nil {
		return err
	}
	if IsDisposable(e) {
		return ErrDisposableEmail
	}
	if err := checkPassword(pw); err != nil {
		return err
	}
	now := s.clock()
	if !s.allow("rg:"+e, resetPerAddress, now) || !s.allow("rgi:"+ip, resetPerIP, now) {
		return ErrTooManyAttempts
	}
	h, err := HashPassword(pw)
	if err != nil {
		return err
	}
	if _, _, err := s.Meta.AccountByEmail(ctx, e); err == nil {
		s.deliver(e, "Vous avez déjà un compte fastanalytics",
			"Quelqu'un a demandé la création d'un compte fastanalytics avec cette adresse, qui en possède déjà un.\n\n"+
				"Pour vous connecter, ouvrez "+strings.TrimRight(s.BaseURL, "/")+"/ ; en cas d'oubli, utilisez « Mot de passe oublié ? ».\n"+
				"Si vous n'êtes pas à l'origine de cette demande, ignorez ce message.\n")
		return nil
	}
	tok, err := s.Meta.CreatePending(ctx, e, h, verifyTTL)
	if err != nil {
		return err
	}
	s.deliver(e, "Confirmez votre adresse e-mail",
		"Bienvenue sur fastanalytics !\n\nOuvrez ce lien pour confirmer votre adresse et activer votre compte (valable 24 heures, utilisable une seule fois) :\n"+
			strings.TrimRight(s.BaseURL, "/")+"/#/verify?token="+tok+"\n\n"+
			"Si vous n'êtes pas à l'origine de cette demande, ignorez ce message : aucun compte ne sera créé.\n")
	return nil
}

// VerifyRegistration creates the account for a confirmation link from
// RequestRegistration. The link is spent on use.
func (s *Service) VerifyRegistration(ctx context.Context, token string) (meta.Account, error) {
	if s.Registration == "closed" {
		return meta.Account{}, ErrRegistrationClosed
	}
	email, hash, err := s.Meta.ConsumePending(ctx, token)
	if err != nil {
		return meta.Account{}, ErrInvalidVerifyToken
	}
	a, err := s.Meta.CreateAccount(ctx, email, hash, "user")
	if errors.Is(err, meta.ErrConflict) {
		return a, ErrEmailTaken
	}
	return a, err
}

var (
	dummyOnce sync.Once
	dummyHash string
)

func (s *Service) locked(keys []string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, k := range keys {
		if f := s.fails[k]; f != nil && now.Before(f.until) {
			return true
		}
	}
	return false
}

func (s *Service) record(keys []string, now time.Time, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fails == nil {
		s.fails = map[string]*failState{}
	}
	if len(s.fails) > 10000 {
		for k, f := range s.fails {
			if now.Sub(f.last) > time.Hour {
				delete(s.fails, k)
			}
		}
	}
	for _, k := range keys {
		if ok {
			delete(s.fails, k)
			continue
		}
		f := s.fails[k]
		if f == nil {
			f = &failState{}
			s.fails[k] = f
		}
		f.n++
		f.last = now
		if f.n >= failFree {
			d := time.Second << uint(min(f.n-failFree, 10))
			if d > maxLock {
				d = maxLock
			}
			f.until = now.Add(d)
		}
	}
}

// Login checks credentials and opens a session. Failed attempts per e-mail
// and per IP trigger increasing lockouts.
func (s *Service) Login(ctx context.Context, email, pw, userAgent, ip string) (string, meta.Account, error) {
	e := strings.ToLower(strings.TrimSpace(email))
	keys := []string{"e:" + e, "i:" + ip}
	now := s.clock()
	if s.locked(keys, now) {
		return "", meta.Account{}, ErrTooManyAttempts
	}
	acc, hash, err := s.Meta.AccountByEmail(ctx, e)
	if err != nil {
		dummyOnce.Do(func() { dummyHash, _ = HashPassword("dummy-password-for-timing") })
		hash = dummyHash // keep timing similar for unknown accounts
	}
	ok := VerifyPassword(hash, pw) && err == nil && !acc.Disabled
	s.record(keys, now, ok)
	if !ok {
		return "", meta.Account{}, ErrInvalidCredentials
	}
	if acc.TwoFactor {
		return "", acc, ErrTwoFactorRequired
	}
	tok, err := s.Meta.CreateSession(ctx, acc.ID, userAgent, sessionTTL)
	return tok, acc, err
}

// NewSession opens a session for an account that was just created.
func (s *Service) NewSession(ctx context.Context, acc meta.Account, userAgent string) (string, error) {
	return s.Meta.CreateSession(ctx, acc.ID, userAgent, sessionTTL)
}
