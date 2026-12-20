export interface LiveHit {
  t: string;
  path: string;
  referrer: string;
  country: string;
  city: string;
  lat: number;
  lon: number;
  browser: string;
  os: string;
  device_type: string;
}
export interface Minute { t: string; views: number }
export interface LiveRow { value: string; visitors: number; views: number }
export interface LiveRes {
  now: string;
  online: number;
  per_minute: Minute[];
  recent: LiveHit[];
  top_pages: LiveRow[];
  top_countries: LiveRow[];
}

/** For each row of `next`, whether it arrived since `prev` (null = first load: nothing is new). */
export function fresh(prev: LiveHit[] | null, next: LiveHit[]): boolean[] {
  if (prev === null) return next.map(() => false);
  const newest = prev.reduce((m, r) => Math.max(m, Date.parse(r.t)), -Infinity);
  return next.map((r) => Date.parse(r.t) > newest);
}

/** Delay before the next poll in ms, or null to pause while the page is hidden. */
export function nextDelay(s: { ok: boolean; hidden: boolean }): number | null {
  if (s.hidden) return null;
  return s.ok ? 3000 : 10000;
}

export interface LivePoint { city: string; country: string; lat: number; lon: number; count: number; fresh: boolean }

/** One point per located city in the feed. `fresh` marks cities that got a visit newer than `prevNewest` (ms; undefined on first load). */
export function livePoints(recent: LiveHit[], prevNewest?: number): LivePoint[] {
  const m = new Map<string, LivePoint>();
  for (const r of recent) {
    if (!r.lat && !r.lon) continue;
    const key = `${r.lat}:${r.lon}`;
    const isNew = prevNewest !== undefined && Date.parse(r.t) > prevNewest;
    const p = m.get(key);
    if (p) { p.count++; p.fresh ||= isNew; }
    else m.set(key, { city: r.city, country: r.country, lat: r.lat, lon: r.lon, count: 1, fresh: isNew });
  }
  return [...m.values()];
}
