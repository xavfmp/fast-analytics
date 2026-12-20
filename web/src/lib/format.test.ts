import { describe, expect, it } from 'vitest';
import { formatBucket, formatDelta, formatNumber, niceTicks, previousCaption, tickStep } from './format';

const N = '\u00a0';

describe('formatNumber', () => {
  it('formats small numbers in full', () => {
    expect(formatNumber(0)).toBe('0');
    expect(formatNumber(999)).toBe('999');
    expect(formatNumber(1234)).toBe(`1${N}234`);
    expect(formatNumber(9999)).toBe(`9${N}999`);
  });
  it('compacts thousands and millions with a decimal comma', () => {
    expect(formatNumber(12345)).toBe(`12,3${N}k`);
    expect(formatNumber(12000)).toBe(`12${N}k`);
    expect(formatNumber(1234567)).toBe(`1,2${N}M`);
  });
  it('handles non-finite input', () => {
    expect(formatNumber(NaN)).toBe('–');
  });
});

describe('formatDelta', () => {
  it('has no percentage without a baseline', () => {
    expect(formatDelta(5, 0)).toEqual({ pct: null, sign: 'up' });
    expect(formatDelta(0, 0)).toEqual({ pct: null, sign: 'flat' });
  });
  it('computes signed relative change', () => {
    expect(formatDelta(150, 100)).toEqual({ pct: 50, sign: 'up' });
    expect(formatDelta(50, 100)).toEqual({ pct: -50, sign: 'down' });
    expect(formatDelta(100, 100)).toEqual({ pct: 0, sign: 'flat' });
  });
});

describe('niceTicks', () => {
  it('returns round ticks covering the max', () => {
    expect(niceTicks(7, 4)).toEqual([0, 2, 4, 6, 8]);
    expect(niceTicks(0, 4)).toEqual([0, 1]);
    const t = niceTicks(1234, 4);
    expect(t[0]).toBe(0);
    expect(t[t.length - 1]).toBeGreaterThanOrEqual(1234);
  });
});

describe('formatBucket', () => {
  it('monthly axis labels carry the year, so multi-year ranges stay readable', () => {
    expect(formatBucket(new Date(Date.UTC(2024, 7, 15)), 'month', 'UTC')).toMatch(/août.*24/);
  });
  it('uses the site timezone', () => {
    const d = new Date('2026-12-01T23:30:00Z');
    expect(formatBucket(d, 'day', 'Pacific/Auckland')).toContain('2');
    expect(formatBucket(d, 'hour', 'UTC')).toMatch(/23[:h]30/);
    expect(formatBucket(d, '15min', 'UTC')).toMatch(/23[:h]30/);
    expect(formatBucket(d, '15min', 'UTC', true)).toMatch(/\d.*23[:h]30/);
  });
});

describe('tickStep', () => {
  it('shows every point when there is room', () => {
    expect(tickStep(5, 8, 'day')).toBe(1);
  });
  it('spaces labels so at most `target` fit', () => {
    expect(tickStep(30, 7, 'day')).toBe(5);
  });
  it('keeps 15-minute labels on whole hours: the step is a multiple of 4', () => {
    expect(tickStep(60, 7, '15min')).toBe(12);
    expect(tickStep(96, 6, '15min') % 4).toBe(0);
    expect(tickStep(10, 20, '15min')).toBe(4);
  });
});

describe('previousCaption', () => {
  it('states the previous value so a missing percentage is never a mystery', () => {
    expect(previousCaption(400)).toBe('vs 400 la période précédente');
    expect(previousCaption(0)).toBe('vs 0 la période précédente');
  });
  it('groups thousands like the rest of the interface', () => {
    expect(previousCaption(8259)).toBe(`vs ${formatNumber(8259)} la période précédente`);
  });
});
