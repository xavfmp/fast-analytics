import { describe, expect, it } from 'vitest';
import { parseHash } from './store';

describe('parseHash', () => {
  it('defaults to /', () => {
    expect(parseHash('').path).toBe('/');
    expect(parseHash('#').path).toBe('/');
  });
  it('splits path and query', () => {
    const r = parseHash('#/register?invite=abc_DEF-1');
    expect(r.path).toBe('/register');
    expect(r.query.get('invite')).toBe('abc_DEF-1');
  });
  it('keeps site paths intact', () => {
    expect(parseHash('#/site/12').path).toBe('/site/12');
  });
});
