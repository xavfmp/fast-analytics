import { describe, expect, it } from 'vitest';
import { monogram } from './avatar';

describe('monogram', () => {
  it('uses the first alphanumeric character in upper case', () => {
    expect(monogram('Google').letter).toBe('G');
    expect(monogram('  .news.ycombinator.com').letter).toBe('N');
  });
  it('falls back to ? on empty input', () => {
    expect(monogram('').letter).toBe('?');
    expect(monogram('...').letter).toBe('?');
  });
  it('has a stable hue independent of case, within 0-359', () => {
    expect(monogram('google').hue).toBe(monogram('GOOGLE').hue);
    const h = monogram('github.com').hue;
    expect(h).toBeGreaterThanOrEqual(0);
    expect(h).toBeLessThan(360);
  });
});
