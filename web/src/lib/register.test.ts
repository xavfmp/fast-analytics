import { describe, expect, it } from 'vitest';
import { registerApiError, verifyApiError } from './register';

describe('registerApiError', () => {
  it('explains disposable addresses', () => {
    expect(registerApiError(400, 'disposable email addresses are not accepted')).toBe("Les adresses e-mail jetables ne sont pas acceptées. Utilisez votre adresse habituelle.");
  });
  it('explains the other refusals', () => {
    expect(registerApiError(400, 'invalid email address')).toBe("Cette adresse e-mail n'est pas valide.");
    expect(registerApiError(400, 'password must be 10 to 256 characters')).toBe('Le mot de passe doit faire entre 10 et 256 caractères.');
    expect(registerApiError(409, 'email already registered')).toBe('Un compte existe déjà avec cette adresse.');
    expect(registerApiError(429, 'x')).toBe('Trop de tentatives : réessayez dans une heure.');
    expect(registerApiError(403, 'registration is closed')).toBe("Les inscriptions sont fermées sur cette instance.");
    expect(registerApiError(500, 'boom')).toBe('Inscription impossible, réessayez.');
  });
});

describe('verifyApiError', () => {
  it('distinguishes a bad link from other failures', () => {
    expect(verifyApiError(400, 'invalid or expired confirmation link')).toContain('invalide ou a expiré');
    expect(verifyApiError(409, 'email already registered')).toContain('déjà');
    expect(verifyApiError(500, 'x')).toBe('Confirmation impossible, réessayez.');
  });
});
