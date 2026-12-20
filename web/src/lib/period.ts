import type { PeriodKey, Range } from './types';

export const PERIODS: { key: PeriodKey; label: string }[] = [
  { key: 'today', label: "Aujourd'hui" },
  { key: '7d', label: '7 jours' },
  { key: '30d', label: '30 jours' },
  { key: '90d', label: '90 jours' },
  { key: '12m', label: '12 mois' },
];

/** Range of a preset ending now. Days start at local midnight; the server buckets in the site's timezone. */
export function computeRange(key: PeriodKey, now = new Date()): Range {
  const startOfDay = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  const daysAgo = (n: number) => new Date(startOfDay.getFullYear(), startOfDay.getMonth(), startOfDay.getDate() - n);
  switch (key) {
    case 'today': return { from: startOfDay, to: now, interval: '15min' };
    case '7d': return { from: daysAgo(6), to: now, interval: 'day' };
    case '30d': return { from: daysAgo(29), to: now, interval: 'day' };
    case '90d': return { from: daysAgo(89), to: now, interval: 'week' };
    default: return { from: new Date(now.getFullYear(), now.getMonth() - 11, 1), to: now, interval: 'month' };
  }
}
