import { describe, expect, it } from 'vitest';
import { newPasswordProblem, passwordApiError, passwordProblem, resetApiError } from './password';

const ok = 'x'.repeat(12);

describe('passwordProblem', () => {
  it('asks for the current password', () => {
    expect(passwordProblem('', ok, ok)).toBe('Saisissez votre mot de passe actuel.');
  });
  it('enforces 10 to 256 characters on the new password', () => {
    const msg = 'Le nouveau mot de passe doit faire entre 10 et 256 caractères.';
    expect(passwordProblem('old-password', 'x'.repeat(9), 'x'.repeat(9))).toBe(msg);
    expect(passwordProblem('old-password', 'x'.repeat(257), 'x'.repeat(257))).toBe(msg);
    expect(passwordProblem('old-password', 'x'.repeat(10), 'x'.repeat(10))).toBeNull();
    expect(passwordProblem('old-password', 'x'.repeat(256), 'x'.repeat(256))).toBeNull();
  });
  it('refuses a new password equal to the current one', () => {
    expect(passwordProblem(ok, ok, ok)).toBe('Le nouveau mot de passe doit être différent de l’actuel.');
  });
  it('refuses a mismatching confirmation', () => {
    expect(passwordProblem('old-password', ok, ok + 'y')).toBe('Les deux mots de passe ne correspondent pas.');
  });
  it('accepts a valid change', () => {
    expect(passwordProblem('old-password', ok, ok)).toBeNull();
  });
});

describe('passwordApiError', () => {
  it('explains each answer of the server in French', () => {
    expect(passwordApiError(401)).toBe('Mot de passe actuel incorrect.');
    expect(passwordApiError(429)).toBe('Trop d’essais, réessayez dans une minute.');
    expect(passwordApiError(400)).toBe('Le nouveau mot de passe est refusé : 10 à 256 caractères, différent de l’actuel.');
    expect(passwordApiError(500)).toBe('Changement impossible, réessayez.');
  });
});

describe('newPasswordProblem', () => {
  it('checks length then confirmation, without a current password', () => {
    expect(newPasswordProblem('x'.repeat(9), 'x'.repeat(9))).toBe('Le nouveau mot de passe doit faire entre 10 et 256 caractères.');
    expect(newPasswordProblem(ok, ok + 'y')).toBe('Les deux mots de passe ne correspondent pas.');
    expect(newPasswordProblem(ok, ok)).toBeNull();
  });
});

describe('resetApiError', () => {
  it('tells an expired link from a refused password', () => {
    expect(resetApiError(400, 'invalid or expired reset link')).toBe('Ce lien est invalide ou a expiré. Refaites une demande de réinitialisation.');
    expect(resetApiError(400, 'password must be 10 to 256 characters')).toBe('Le nouveau mot de passe doit faire entre 10 et 256 caractères.');
    expect(resetApiError(500, 'internal error')).toBe('Réinitialisation impossible, réessayez.');
  });
});
