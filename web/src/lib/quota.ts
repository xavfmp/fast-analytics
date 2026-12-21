import { tr } from './i18n';

export interface Quota { limited: boolean; full: boolean; label: string }

// siteQuota describes the per-account site limit shown on the home page.
export function siteQuota(max: number | undefined, role: string | undefined, count: number): Quota {
  if (!max || max <= 0 || role === 'admin') return { limited: false, full: false, label: '' };
  return { limited: true, full: count >= max, label: `${count}/${max} ${tr(max > 1 ? 'sites' : 'site')}` };
}
