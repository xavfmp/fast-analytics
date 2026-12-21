import { describe, expect, it } from 'vitest';
import { rampColor, RAMP, shade, shades } from './choropleth';

describe('shade', () => {
  it('goes from the quietest to the busiest country on a log scale', () => {
    expect(shade(1, 1000)).toBe(0);
    expect(shade(1000, 1000)).toBe(1);
    expect(shade(10, 1000)).toBeCloseTo(1 / 3, 5);
    expect(shade(0, 1000)).toBe(0);
  });
  it('lights a lone country fully', () => {
    expect(shade(1, 1)).toBe(1);
    expect(shade(5, 5)).toBe(1);
  });
});

describe('rampColor', () => {
  it('starts and ends on the ramp ends and blends in between', () => {
    expect(rampColor(0)).toBe(RAMP[0]);
    expect(rampColor(1)).toBe(RAMP[3]);
    expect(rampColor(-3)).toBe(RAMP[0]);
    expect(rampColor(7)).toBe(RAMP[3]);
    expect(rampColor(0.5)).toMatch(/^#[0-9a-f]{6}$/);
    expect(rampColor(1 / 3)).toBe(RAMP[1]);
  });
});

describe('shades', () => {
  it('keeps real countries with visitors and normalises their codes', () => {
    const m = shades([{ value: 'FR', visitors: 100 }, { value: 'us', visitors: 10 }, { value: '', visitors: 50 }, { value: 'XX1', visitors: 5 }, { value: 'DE', visitors: 0 }]);
    expect([...m.keys()].sort()).toEqual(['FR', 'US']);
    expect(m.get('FR')!.t).toBe(1);
    expect(m.get('US')!.t).toBeCloseTo(0.5, 5);
  });
  it('is empty without data', () => {
    expect(shades([]).size).toBe(0);
  });
});
