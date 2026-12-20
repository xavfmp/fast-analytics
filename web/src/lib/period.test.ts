import { describe, expect, it } from 'vitest';
import { availablePeriods, computeRange } from './period';

const now = new Date(2026, 11, 20, 15, 30); // local time

describe('computeRange', () => {
  it('today starts at local midnight with 15-minute buckets', () => {
    const r = computeRange('today', now);
    expect(r.from).toEqual(new Date(2026, 11, 20));
    expect(r.interval).toBe('15min');
    expect(r.to).toEqual(now);
  });
  it('7d and 30d include today as the last day', () => {
    expect(computeRange('7d', now).from).toEqual(new Date(2026, 11, 14));
    expect(computeRange('30d', now).from).toEqual(new Date(2026, 10, 21));
    expect(computeRange('30d', now).interval).toBe('day');
  });
  it('12m starts at the first of the month eleven months ago', () => {
    const r = computeRange('12m', now);
    expect(r.from).toEqual(new Date(2026, 0, 1));
    expect(r.interval).toBe('month');
  });
  it('multi-year presets start at the first of the month, monthly buckets', () => {
    expect(computeRange('24m', now).from).toEqual(new Date(2025, 0, 1));
    expect(computeRange('36m', now).from).toEqual(new Date(2024, 0, 1));
    expect(computeRange('60m', now).from).toEqual(new Date(2022, 0, 1));
    expect(computeRange('60m', now).interval).toBe('month');
  });
  it('offers longer periods only when the retention allows them', () => {
    const keys = (m: number) => availablePeriods(m).map((p) => p.key);
    expect(keys(12)).toEqual(['today', '7d', '30d', '90d', '12m']);
    expect(keys(24)).toEqual(['today', '7d', '30d', '90d', '12m', '24m']);
    expect(keys(60)).toEqual(['today', '7d', '30d', '90d', '12m', '24m', '36m', '60m']);
    expect(availablePeriods(60).at(-1)?.label).toBe('5 ans');
  });
  it('never exceeds the API point cap (2000)', () => {
    for (const k of ['today', '7d', '30d', '90d', '12m', '24m', '36m', '60m'] as const) {
      const r = computeRange(k, now);
      const step = { '15min': 9e5, hour: 3.6e6, day: 864e5, week: 6048e5, month: 2419e6 }[r.interval];
      expect((r.to.getTime() - r.from.getTime()) / step).toBeLessThan(2000);
    }
  });
});
