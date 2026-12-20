import type { City } from './types';

export interface Cluster {
  lat: number;
  lon: number;
  visitors: number;
  views: number;
  count: number;
  cities: City[];
}

/** Side, in degrees, of a grid cell that is about `px` pixels wide at the given Leaflet zoom level (256 px tiles). */
export function cellDegrees(zoom: number, px = 40): number {
  return (360 / 2 ** zoom / 256) * px;
}

/** Groups cities falling in the same grid cell (`px` pixels wide on screen); the group sits at the visitor-weighted centre. Biggest groups first. */
export function clusterCities(cities: City[], zoom: number, px = 40): Cluster[] {
  const cell = cellDegrees(zoom, px);
  const cells = new Map<string, City[]>();
  for (const c of cities) {
    const key = `${Math.floor(c.lat / cell)}:${Math.floor(c.lon / cell)}`;
    const l = cells.get(key);
    if (l) l.push(c);
    else cells.set(key, [c]);
  }
  const out: Cluster[] = [];
  for (const group of cells.values()) {
    const visitors = group.reduce((a, c) => a + c.visitors, 0);
    const w = (c: City) => (visitors > 0 ? c.visitors / visitors : 1 / group.length);
    out.push({
      lat: group.reduce((a, c) => a + c.lat * w(c), 0),
      lon: group.reduce((a, c) => a + c.lon * w(c), 0),
      visitors,
      views: group.reduce((a, c) => a + c.views, 0),
      count: group.length,
      cities: group,
    });
  }
  return out.sort((a, b) => b.visitors - a.visitors);
}

/** [lat, lon, weight] triples for a heat layer: sqrt-scaled so one huge city does not wash out the rest, busiest = 1. */
export function heatPoints(cities: City[]): [number, number, number][] {
  const max = Math.max(1, ...cities.map((c) => c.visitors));
  return cities.map((c) => [c.lat, c.lon, Math.max(0.1, Math.sqrt(c.visitors / max))]);
}
