import { describe, expect, it } from 'vitest';
import { fresh, livePoints, nextDelay, type LiveHit } from './live';

const h = (t: string, path = '/'): LiveHit => ({ t, path, referrer: '', country: 'FR', city: '', lat: 0, lon: 0, browser: '', os: '', device_type: '' });

describe('fresh', () => {
  it('marks rows newer than the newest previously seen', () => {
    const prev = [h('2026-12-20T12:00:05Z'), h('2026-12-20T12:00:01Z')];
    const next = [h('2026-12-20T12:00:09Z'), h('2026-12-20T12:00:05Z'), h('2026-12-20T12:00:01Z')];
    expect(fresh(prev, next)).toEqual([true, false, false]);
  });
  it('marks nothing on the first load', () => {
    expect(fresh(null, [h('2026-12-20T12:00:05Z')])).toEqual([false]);
  });
  it('marks nothing when the feed was empty and stays empty', () => {
    expect(fresh([], [])).toEqual([]);
  });
  it('marks every row when an empty feed gets its first hits after a first load', () => {
    expect(fresh([], [h('2026-12-20T12:00:05Z')])).toEqual([true]);
  });
});

describe('nextDelay', () => {
  it('polls every 3 s when visible and healthy', () => {
    expect(nextDelay({ ok: true, hidden: false })).toBe(3000);
  });
  it('backs off to 10 s after an error', () => {
    expect(nextDelay({ ok: false, hidden: false })).toBe(10000);
  });
  it('pauses (null) while the page is hidden', () => {
    expect(nextDelay({ ok: true, hidden: true })).toBeNull();
    expect(nextDelay({ ok: false, hidden: true })).toBeNull();
  });
});

describe('livePoints', () => {
  const at = (t: string, city: string, lat: number, lon: number): LiveHit => ({ ...h(t), city, lat, lon });
  it('groups visits of the same city and counts them', () => {
    const pts = livePoints([at('2026-01-01T10:02:00Z', 'Lille', 50.63, 3.06), at('2026-01-01T10:01:00Z', 'Lille', 50.63, 3.06), at('2026-01-01T10:00:00Z', 'Paris', 48.86, 2.35)]);
    expect(pts).toHaveLength(2);
    expect(pts.find((p) => p.city === 'Lille')?.count).toBe(2);
  });
  it('skips visits without coordinates', () => {
    expect(livePoints([at('2026-01-01T10:00:00Z', '', 0, 0)])).toEqual([]);
  });
  it('flags the points that received a visit after the given previous newest time', () => {
    const rows = [at('2026-01-01T10:02:00Z', 'Lille', 50.63, 3.06), at('2026-01-01T10:00:00Z', 'Paris', 48.86, 2.35)];
    const pts = livePoints(rows, Date.parse('2026-01-01T10:01:00Z'));
    expect(pts.find((p) => p.city === 'Lille')?.fresh).toBe(true);
    expect(pts.find((p) => p.city === 'Paris')?.fresh).toBe(false);
  });
  it('never flags anything on the first load', () => {
    expect(livePoints([at('2026-01-01T10:02:00Z', 'Lille', 50.63, 3.06)]).every((p) => !p.fresh)).toBe(true);
  });
});
