import { describe, expect, it } from 'vitest';
import { easeOutCubic, interpolate, prefersReducedMotion } from './motion';

describe('motion', () => {
  it('easeOutCubic is anchored at 0 and 1 and decelerates', () => {
    expect(easeOutCubic(0)).toBe(0);
    expect(easeOutCubic(1)).toBe(1);
    expect(easeOutCubic(0.5)).toBeGreaterThan(0.5);
  });
  it('easeOutCubic clamps out-of-range input', () => {
    expect(easeOutCubic(-1)).toBe(0);
    expect(easeOutCubic(2)).toBe(1);
  });
  it('interpolate mixes linearly', () => {
    expect(interpolate(10, 20, 0.5)).toBe(15);
    expect(interpolate(5, 5, 0.3)).toBe(5);
  });
  it('prefersReducedMotion is false outside a browser', () => {
    expect(prefersReducedMotion()).toBe(false);
  });
});
