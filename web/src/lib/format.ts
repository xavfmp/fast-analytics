import { get } from 'svelte/store';
import { intlTag, locale, tr } from './i18n';

const NBSP = '\u00a0';
const fr = () => get(locale) === 'fr';

function group(n: number): string {
  return String(Math.round(n)).replace(/\B(?=(\d{3})+(?!\d))/g, fr() ? NBSP : ',');
}

function compact(v: number, unit: string): string {
  const r = Math.round(v * 10) / 10;
  return fr() ? String(r).replace('.', ',') + NBSP + unit : String(r) + unit;
}

/** French: 1234 → "1 234", 12345 → "12,3 k", 1234567 → "1,2 M". English: "1,234", "12.3k", "1.2M". */
export function formatNumber(n: number): string {
  if (!Number.isFinite(n)) return '–';
  const a = Math.abs(n);
  const sign = n < 0 ? '−' : '';
  if (a < 10_000) return sign + group(a);
  if (a < 1_000_000) return sign + compact(a / 1_000, 'k');
  if (a < 1_000_000_000) return sign + compact(a / 1_000_000, 'M');
  return sign + compact(a / 1_000_000_000, fr() ? 'Md' : 'B');
}

export interface Delta {
  pct: number | null;
  sign: 'up' | 'down' | 'flat';
}

/** Relative change versus the previous period. pct is null when there is no baseline. */
export function formatDelta(cur: number, prev: number): Delta {
  if (prev === 0) return { pct: null, sign: cur > 0 ? 'up' : 'flat' };
  const pct = Math.round(((cur - prev) / prev) * 100);
  return { pct, sign: pct > 0 ? 'up' : pct < 0 ? 'down' : 'flat' };
}

/** Round tick values 0..top covering `max` with about `count` intervals (1, 2, 5 × 10^k steps). */
export function niceTicks(max: number, count = 4): number[] {
  const m = Math.max(1, max);
  const raw = m / count;
  const mag = Math.pow(10, Math.floor(Math.log10(raw)));
  const f = raw / mag;
  const step = Math.max(1, (f <= 1 ? 1 : f <= 2 ? 2 : f <= 5 ? 5 : 10) * mag); // counts: never fractional
  const out: number[] = [];
  for (let v = 0; v < m + step - 1e-9; v += step) out.push(Math.round(v * 1e6) / 1e6);
  return out;
}

export type Interval = '15min' | 'hour' | 'day' | 'week' | 'month';

/** Label of a time bucket in the site's timezone. */
export function formatBucket(d: Date, interval: Interval, tz: string, long = false): string {
  const opt: Intl.DateTimeFormatOptions = { timeZone: tz };
  if (interval === 'hour' || interval === '15min') Object.assign(opt, long ? { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' } : { hour: '2-digit', minute: '2-digit' });
  else if (interval === 'month') Object.assign(opt, long ? { month: 'long', year: 'numeric' } : { month: 'short', year: '2-digit' });
  else Object.assign(opt, long ? { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric' } : { day: 'numeric', month: 'short' });
  return new Intl.DateTimeFormat(intlTag(), opt).format(d);
}

/** Distance in points between two x-axis labels so that about `target` fit. 15-minute points keep labels on whole hours. */
export function tickStep(n: number, target: number, interval: Interval): number {
  const step = Math.max(1, Math.ceil(n / Math.max(1, target)));
  return interval === '15min' ? Math.ceil(step / 4) * 4 : step;
}

/** Caption under a KPI delta: always says what the comparison is against, even when no percentage can be computed. */
export function previousCaption(prev: number): string {
  return tr('vs {n} la période précédente', { n: formatNumber(prev) });
}
