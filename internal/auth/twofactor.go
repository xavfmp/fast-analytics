package auth

import (
	"context"
	"errors"
	"strconv"
	"time"

	"fastanalytics/internal/store/meta"
)

var (
	ErrTwoFactorRequired = errors.New("second factor required")
	ErrInvalidCode       = errors.New("invalid code")
	ErrTicketExpired     = errors.New("login expired, sign in again")
	ErrTwoFactorState    = errors.New("two-factor authentication is not in a state that allows this")
)

const (
	ticketTTL      = 5 * time.Minute
	ticketTries    = 5
	recoveryCount  = 10
	totpIssuerName = "fastanalytics"
)

// verifyPassword checks the account's current password, counting failures
// towards the same per-account lockout as ChangePassword.
func (s *Service) verifyPassword(ctx context.Context, acc meta.Account, password string) error {
	keys := []string{"a:" + strconv.FormatInt(acc.ID, 10)}
	now := s.clock()
	if s.locked(keys, now) {
		return ErrTooManyAttempts
	}
	_, hash, err := s.Meta.AccountByEmail(ctx, acc.Email)
	if err != nil {
		return err
	}
	ok := VerifyPassword(hash, password)
	s.record(keys, now, ok)
	if !ok {
		return ErrInvalidCredentials
	}
	return nil
}

// checkSecondFactor accepts a current TOTP code (each time step once) or an
// unused recovery code.
func (s *Service) checkSecondFactor(ctx context.Context, id int64, code string) (bool, error) {
	secret, enabled, last, err := s.Meta.TOTPState(ctx, id)
	if err != nil || !enabled {
		return false, err
	}
	if step, ok := VerifyTOTP(secret, code, s.clock(), last); ok {
		return s.Meta.AdvanceTOTPStep(ctx, id, step)
	}
	if len(NormalizeRecovery(code)) != 12 { // recovery codes are 12 characters
		return false, nil
	}
	return s.Meta.UseRecoveryCode(ctx, id, hashRecovery(code))
}

// NewTicket opens the second step of a login for an account whose password
// was just accepted (Login returned ErrTwoFactorRequired).
func (s *Service) NewTicket(ctx context.Context, acc meta.Account) (string, error) {
	return s.Meta.CreateTicket(ctx, acc.ID, ticketTTL)
}

// LoginTwoFactor completes a login with a TOTP or recovery code. A ticket
// allows a handful of attempts, then dies.
func (s *Service) LoginTwoFactor(ctx context.Context, ticket, code, userAgent, ip string) (string, meta.Account, error) {
	id, err := s.Meta.UseTicket(ctx, ticket, ticketTries)
	if err != nil {
		return "", meta.Account{}, ErrTicketExpired
	}
	acc, err := s.Meta.AccountByID(ctx, id)
	if err != nil || acc.Disabled || !acc.TwoFactor {
		return "", meta.Account{}, ErrTicketExpired
	}
	ok, err := s.checkSecondFactor(ctx, id, code)
	if err != nil {
		return "", meta.Account{}, err
	}
	if !ok {
		return "", meta.Account{}, ErrInvalidCode
	}
	s.Meta.DeleteTicket(ctx, ticket)
	tok, err := s.Meta.CreateSession(ctx, id, userAgent, sessionTTL)
	return tok, acc, err
}

// TwoFactorSetup creates a pending secret and the otpauth URL for its QR code.
func (s *Service) TwoFactorSetup(ctx context.Context, acc meta.Account) (secret, uri string, err error) {
	secret = NewTOTPSecret()
	if err := s.Meta.SetPendingTOTP(ctx, acc.ID, secret); err != nil {
		return "", "", ErrTwoFactorState
	}
	return secret, TOTPURI(secret, acc.Email, totpIssuerName), nil
}

func hashAll(codes []string) []string {
	out := make([]string, len(codes))
	for i, c := range codes {
		out[i] = hashRecovery(c)
	}
	return out
}

// TwoFactorEnable activates the pending secret once the user proves their
// app produces a valid code, and returns the recovery codes (shown once).
func (s *Service) TwoFactorEnable(ctx context.Context, acc meta.Account, code string) ([]string, error) {
	secret, enabled, _, err := s.Meta.TOTPState(ctx, acc.ID)
	if err != nil {
		return nil, err
	}
	if enabled || secret == "" {
		return nil, ErrTwoFactorState
	}
	step, ok := VerifyTOTP(secret, code, s.clock(), 0)
	if !ok {
		return nil, ErrInvalidCode
	}
	codes := NewRecoveryCodes(recoveryCount)
	if err := s.Meta.EnableTOTP(ctx, acc.ID, step, hashAll(codes)); err != nil {
		return nil, err
	}
	return codes, nil
}

// TwoFactorDisable turns 2FA off after checking the password and a code.
func (s *Service) TwoFactorDisable(ctx context.Context, acc meta.Account, password, code string) error {
	if err := s.verifyPassword(ctx, acc, password); err != nil {
		return err
	}
	ok, err := s.checkSecondFactor(ctx, acc.ID, code)
	if err != nil {
		return err
	}
	if !ok {
		s.record([]string{"a:" + strconv.FormatInt(acc.ID, 10)}, s.clock(), false)
		return ErrInvalidCode
	}
	return s.Meta.DisableTOTP(ctx, acc.ID)
}

// RegenerateRecovery replaces the recovery codes after checking the password.
func (s *Service) RegenerateRecovery(ctx context.Context, acc meta.Account, password string) ([]string, error) {
	if err := s.verifyPassword(ctx, acc, password); err != nil {
		return nil, err
	}
	_, enabled, _, err := s.Meta.TOTPState(ctx, acc.ID)
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, ErrTwoFactorState
	}
	codes := NewRecoveryCodes(recoveryCount)
	return codes, s.Meta.ReplaceRecoveryCodes(ctx, acc.ID, hashAll(codes))
}
