import { describe, expect, it } from 'vitest';
import { cleanCode, codeProblem, recoveryText, twoFactorApiError } from './twofactor';

describe('codeProblem', () => {
  it('asks for a code', () => {
    expect(codeProblem('  ')).toBe('Saisissez le code.');
  });
  it('accepts a 6-digit code, with spaces', () => {
    expect(codeProblem('123456')).toBeNull();
    expect(codeProblem('123 456')).toBeNull();
  });
  it('accepts a 12-character recovery code with or without dashes and any case', () => {
    expect(codeProblem('abcd-efgh-jklm')).toBeNull();
    expect(codeProblem('ABCDEFGHJKLM')).toBeNull();
  });
  it('refuses anything else', () => {
    const msg = 'Le code a 6 chiffres, ou 12 caractères pour un code de secours.';
    expect(codeProblem('12345')).toBe(msg);
    expect(codeProblem('1234567')).toBe(msg);
    expect(codeProblem('abcd-efgh')).toBe(msg);
  });
});

describe('cleanCode', () => {
  it('removes spaces from digit codes and leaves recovery codes to the server', () => {
    expect(cleanCode(' 123 456 ')).toBe('123456');
    expect(cleanCode(' abcd-efgh-jklm ')).toBe('abcd-efgh-jklm');
  });
});

describe('twoFactorApiError', () => {
  it('maps server answers to French messages', () => {
    expect(twoFactorApiError(401, 'login expired, sign in again')).toBe('La connexion a expiré, recommencez depuis le mot de passe.');
    expect(twoFactorApiError(401, 'invalid code')).toBe('Code incorrect.');
    expect(twoFactorApiError(401, 'invalid email or password')).toBe('Mot de passe incorrect.');
    expect(twoFactorApiError(429, 'x')).toBe('Trop d’essais, réessayez dans une minute.');
    expect(twoFactorApiError(409, 'x')).toBe('Action impossible dans l’état actuel de la double authentification.');
    expect(twoFactorApiError(500, 'x')).toBe('Opération impossible, réessayez.');
  });
});

describe('recoveryText', () => {
  it('lists the codes under a title', () => {
    expect(recoveryText(['AAAA-BBBB-CCCC', 'DDDD-EEEE-FFFF'])).toBe(
      'Codes de secours fastanalytics (à usage unique)\n\nAAAA-BBBB-CCCC\nDDDD-EEEE-FFFF\n',
    );
  });
});
