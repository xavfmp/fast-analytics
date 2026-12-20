import { describe, expect, it } from 'vitest';
import { siteQuota } from './quota';

describe('siteQuota', () => {
  it('has no limit when max is 0 or missing', () => {
    expect(siteQuota(0, 'user', 7)).toEqual({ limited: false, full: false, label: '' });
    expect(siteQuota(undefined, 'user', 7).limited).toBe(false);
  });
  it('exempts admins', () => {
    expect(siteQuota(5, 'admin', 9).limited).toBe(false);
  });
  it('counts sites against the limit', () => {
    expect(siteQuota(5, 'user', 3)).toEqual({ limited: true, full: false, label: '3/5 sites' });
    expect(siteQuota(5, 'user', 5)).toEqual({ limited: true, full: true, label: '5/5 sites' });
    expect(siteQuota(1, 'user', 0).label).toBe('0/1 site');
  });
});
