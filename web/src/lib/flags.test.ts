import { describe, expect, it } from 'vitest';
import { flagEmoji } from './flags';

describe('flagEmoji', () => {
  it('converts an alpha-2 code, case-insensitively', () => {
    expect(flagEmoji('FR')).toBe('🇫🇷');
    expect(flagEmoji('fr')).toBe('🇫🇷');
  });
  it('returns an empty string for empty or malformed codes', () => {
    expect(flagEmoji('')).toBe('');
    expect(flagEmoji('XXX')).toBe('');
    expect(flagEmoji('1A')).toBe('');
  });
});
