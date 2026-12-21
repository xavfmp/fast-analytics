import { tk } from './i18n';
import type { PeriodKey, Range } from './types';

export const PERIODS: { key: PeriodKey; label: string }[] = [
  { key: 'today', label: tk("Aujourd'hui") },
  { key: '7d', label: tk('7 jours') },
  { key: '30d', label: tk('30 jours') },
  { key: '90d', label: tk('90 jours') },
  { key: '12m', label: tk('12 mois') },
  { key: '24m', label: tk('2 ans') },
  { key: '36m', label: tk('3 ans') },
  { key: '60m', label: tk('5 ans') },
];

const MONTHS: Partial<Record<PeriodKey, number>> = { '12m': 12, '24m': 24, '36m': 36, '60m': 60 };

/** Presets that fit within the server's raw-data retention (12 months at least). */
export function availablePeriods(retentionMonths: number) {
  return PERIODS.filter((p) => (MONTHS[p.key] ?? 0) <= Math.max(12, retentionMonths));
}

/** Range of a preset ending now. Days start at local midnight; the server buckets in the site's timezone. */
export function computeRange(key: PeriodKey, now = new Date()): Range {
  const startOfDay = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  const daysAgo = (n: number) => new Date(startOfDay.getFullYear(), startOfDay.getMonth(), startOfDay.getDate() - n);
  switch (key) {
    case 'today': return { from: startOfDay, to: now, interval: '15min' };
    case '7d': return { from: daysAgo(6), to: now, interval: 'day' };
    case '30d': return { from: daysAgo(29), to: now, interval: 'day' };
    case '90d': return { from: daysAgo(89), to: now, interval: 'week' };
    default: return { from: new Date(now.getFullYear(), now.getMonth() - ((MONTHS[key] ?? 12) - 1), 1), to: now, interval: 'month' };
  }
}
