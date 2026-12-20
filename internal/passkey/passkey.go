// Package passkey implements passkey (WebAuthn) registration and login on top
// of go-webauthn. Passkeys are discoverable credentials and always require user
// verification, so a passkey login replaces both the password and the second factor.
package passkey

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"fastanalytics/internal/store/meta"
)

var (
	ErrExpired = errors.New("passkey request expired, try again")
	ErrTooMany = errors.New("too many passkeys on this account")
	ErrFailed  = errors.New("passkey verification failed")
)

const (
	// MaxPerAccount bounds the passkeys one account can hold.
	MaxPerAccount = 20
	ceremonyTTL   = 5 * time.Minute
	maxPending    = 2000
)

type pending struct {
	session   webauthn.SessionData
	accountID int64 // 0 for a login, which has no account yet
	expires   time.Time
}

// Manager runs the two ceremonies. Their server-side state lives in memory
// for a few minutes and is single use.
type Manager struct {
	WA   *webauthn.WebAuthn
	Meta *meta.Store

	now func() time.Time
	mu  sync.Mutex
	p   map[string]pending
}

// New configures WebAuthn for the instance's public URL: the relying party ID
// is its host name and the only accepted origin is the URL itself.
func New(baseURL string, m *meta.Store) (*Manager, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, fmt.Errorf("passkeys: invalid base URL %q", baseURL)
	}
	wa, err := webauthn.New(&webauthn.Config{
		RPID:          u.Hostname(),
		RPDisplayName: "fastanalytics",
		RPOrigins:     []string{u.Scheme + "://" + u.Host},
	})
	if err != nil {
		return nil, err
	}
	return &Manager{WA: wa, Meta: m, now: time.Now, p: map[string]pending{}}, nil
}

func (m *Manager) clock() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

type user struct {
	acc   meta.Account
	creds []webauthn.Credential
}

func (u user) WebAuthnID() []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, uint64(u.acc.ID))
	return b
}
func (u user) WebAuthnName() string                       { return u.acc.Email }
func (u user) WebAuthnDisplayName() string                { return u.acc.Email }
func (u user) WebAuthnCredentials() []webauthn.Credential { return u.creds }

func (m *Manager) load(ctx context.Context, acc meta.Account) (user, error) {
	list, err := m.Meta.ListPasskeys(ctx, acc.ID)
	if err != nil {
		return user{}, err
	}
	u := user{acc: acc}
	for _, p := range list {
		var c webauthn.Credential
		if json.Unmarshal(p.Data, &c) == nil {
			u.creds = append(u.creds, c)
		}
	}
	return u, nil
}

func (m *Manager) stash(s webauthn.SessionData, accountID int64) string {
	b := make([]byte, 16)
	rand.Read(b)
	id := hex.EncodeToString(b)
	now := m.clock()
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.p) >= maxPending {
		for k, v := range m.p {
			if now.After(v.expires) {
				delete(m.p, k)
			}
		}
		if len(m.p) >= maxPending { // still full: drop everything rather than grow
			m.p = map[string]pending{}
		}
	}
	m.p[id] = pending{session: s, accountID: accountID, expires: now.Add(ceremonyTTL)}
	return id
}

// take removes and returns a ceremony; ownerID must match the account that
// began it (0 for logins).
func (m *Manager) take(id string, ownerID int64) (webauthn.SessionData, error) {
	m.mu.Lock()
	p, ok := m.p[id]
	delete(m.p, id)
	m.mu.Unlock()
	if !ok || m.clock().After(p.expires) || p.accountID != ownerID {
		return webauthn.SessionData{}, ErrExpired
	}
	return p.session, nil
}

// BeginRegistration starts adding a passkey to the account.
func (m *Manager) BeginRegistration(ctx context.Context, acc meta.Account) (string, *protocol.CredentialCreation, error) {
	u, err := m.load(ctx, acc)
	if err != nil {
		return "", nil, err
	}
	if len(u.creds) >= MaxPerAccount {
		return "", nil, ErrTooMany
	}
	opts, session, err := m.WA.BeginRegistration(u,
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired),
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementRequired,
			UserVerification: protocol.VerificationRequired,
		}),
		webauthn.WithExclusions(webauthn.Credentials(u.creds).CredentialDescriptors()),
	)
	if err != nil {
		return "", nil, err
	}
	return m.stash(*session, acc.ID), opts, nil
}

// FinishRegistration verifies the authenticator's answer (the request body)
// and stores the new passkey under name.
func (m *Manager) FinishRegistration(ctx context.Context, acc meta.Account, ceremony, name string, r *http.Request) error {
	session, err := m.take(ceremony, acc.ID)
	if err != nil {
		return err
	}
	u, err := m.load(ctx, acc)
	if err != nil {
		return err
	}
	cred, err := m.WA.FinishRegistration(u, session, r)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrFailed, err)
	}
	if !cred.Flags.UserVerified {
		return fmt.Errorf("%w: user verification is required", ErrFailed)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Passkey du " + m.clock().Format("02/01/2006")
	}
	if len([]rune(name)) > 60 {
		name = string([]rune(name)[:60])
	}
	data, err := json.Marshal(cred)
	if err != nil {
		return err
	}
	if _, err := m.Meta.AddPasskey(ctx, acc.ID, name, cred.ID, data); err != nil {
		return err
	}
	return nil
}

// BeginLogin starts a discoverable login: the browser offers the passkeys it
// holds for this site, so no e-mail address is needed.
func (m *Manager) BeginLogin() (string, *protocol.CredentialAssertion, error) {
	opts, session, err := m.WA.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return "", nil, err
	}
	return m.stash(*session, 0), opts, nil
}

// FinishLogin verifies the assertion and returns the account it belongs to.
func (m *Manager) FinishLogin(ctx context.Context, ceremony string, r *http.Request) (meta.Account, error) {
	session, err := m.take(ceremony, 0)
	if err != nil {
		return meta.Account{}, err
	}
	var acc meta.Account
	handler := func(rawID, userHandle []byte) (webauthn.User, error) {
		if len(userHandle) != 8 {
			return nil, errors.New("bad user handle")
		}
		pk, err := m.Meta.PasskeyByCredentialID(ctx, rawID)
		if err != nil || pk.AccountID != int64(binary.BigEndian.Uint64(userHandle)) {
			return nil, errors.New("unknown credential")
		}
		if acc, err = m.Meta.AccountByID(ctx, pk.AccountID); err != nil || acc.Disabled {
			return nil, errors.New("account unavailable")
		}
		return m.load(ctx, acc)
	}
	_, cred, err := m.WA.FinishPasskeyLogin(handler, session, r)
	if err != nil {
		return meta.Account{}, fmt.Errorf("%w: %v", ErrFailed, err)
	}
	if cred.Authenticator.CloneWarning {
		return meta.Account{}, fmt.Errorf("%w: possible cloned authenticator", ErrFailed)
	}
	pk, err := m.Meta.PasskeyByCredentialID(ctx, cred.ID)
	if err != nil {
		return meta.Account{}, err
	}
	data, err := json.Marshal(cred)
	if err != nil {
		return meta.Account{}, err
	}
	if err := m.Meta.TouchPasskey(ctx, pk.ID, data); err != nil {
		return meta.Account{}, err
	}
	return acc, nil
}
