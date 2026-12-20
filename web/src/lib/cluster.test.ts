import { describe, expect, it } from 'vitest';
import { cellDegrees, clusterCities, heatPoints } from './cluster';
import type { City } from './types';

const c = (city: string, lat: number, lon: number, visitors: number, views = visitors): City => ({ country: 'FR', city, lat, lon, visitors, views });

describe('cellDegrees', () => {
  it('halves each time the zoom increases by one', () => {
    expect(cellDegrees(3) / cellDegrees(4)).toBeCloseTo(2);
  });
  it('is about 56 degrees at zoom 1 for a 40 px cell', () => {
    expect(cellDegrees(1)).toBeCloseTo((360 / 2 ** 1 / 256) * 40, 5);
  });
});

describe('clusterCities', () => {
  const paris = c('Paris', 48.86, 2.35, 10);
  const versailles = c('Versailles', 48.8, 2.13, 2);
  const lyon = c('Lyon', 45.76, 4.84, 5);
  const tokyo = c('Tokyo', 35.68, 139.69, 7);

  it('merges nearby cities at a low zoom and sums their visitors', () => {
    const out = clusterCities([paris, versailles, tokyo], 3);
    expect(out).toHaveLength(2);
    const fr = out.find((k) => k.count === 2)!;
    expect(fr.visitors).toBe(12);
    expect(fr.cities.map((x) => x.city).sort()).toEqual(['Paris', 'Versailles']);
  });
  it('places a cluster at the visitor-weighted centre', () => {
    const k = clusterCities([paris, versailles], 3)[0];
    expect(k.lat).toBeCloseTo((48.86 * 10 + 48.8 * 2) / 12, 5);
    expect(k.lon).toBeCloseTo((2.35 * 10 + 2.13 * 2) / 12, 5);
  });
  it('keeps every city separate at a high zoom', () => {
    expect(clusterCities([paris, versailles, lyon], 14)).toHaveLength(3);
  });
  it('is empty without cities and never produces NaN', () => {
    expect(clusterCities([], 5)).toEqual([]);
    const k = clusterCities([c('Nowhere', 0, 0, 0)], 5)[0];
    expect(Number.isFinite(k.lat) && Number.isFinite(k.lon)).toBe(true);
  });
  it('orders big clusters first so they are drawn first', () => {
    const out = clusterCities([tokyo, paris, versailles], 3);
    expect(out[0].visitors).toBeGreaterThanOrEqual(out[1].visitors);
  });
});

describe('heatPoints', () => {
  it('weights cities by the square root of their visitors, the busiest being 1', () => {
    const pts = heatPoints([c('Paris', 48.86, 2.35, 100), c('Lyon', 45.76, 4.84, 25)]);
    expect(pts[0]).toEqual([48.86, 2.35, 1]);
    expect(pts[1][2]).toBeCloseTo(0.5);
  });
  it('keeps small cities visible with a floor weight and survives empty input', () => {
    const pts = heatPoints([c('Paris', 48.86, 2.35, 10000), c('Tiny', 45, 4, 1)]);
    expect(pts[1][2]).toBeGreaterThanOrEqual(0.1);
    expect(heatPoints([])).toEqual([]);
  });
});
