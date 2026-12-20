import { writable } from 'svelte/store';
import type { Account, PeriodKey, Site } from './types';

export const me = writable<Account | null | undefined>(undefined); // undefined while loading
export const authStatus = writable<{ needs_setup: boolean; registration: string; mail?: boolean; passkeys?: boolean; max_sites?: number } | null>(null);
export const sites = writable<Site[]>([]);

export interface Route { path: string; query: URLSearchParams }

export function parseHash(hash: string): Route {
  const h = hash.replace(/^#/, '') || '/';
  const [path, qs = ''] = h.split('?');
  return { path: path || '/', query: new URLSearchParams(qs) };
}

export const route = writable<Route>(parseHash(typeof location === 'undefined' ? '' : location.hash));
if (typeof window !== 'undefined') {
  window.addEventListener('hashchange', () => route.set(parseHash(location.hash)));
}

export function navigate(path: string) {
  location.hash = '#' + path;
}

export function toggleTheme() {
  const cur = document.documentElement.dataset.theme ??
    (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light');
  const next = cur === 'dark' ? 'light' : 'dark';
  document.documentElement.dataset.theme = next;
  localStorage.setItem('fa-theme', next);
}

const PERIOD_KEYS: PeriodKey[] = ['today', '7d', '30d', '90d', '12m', '24m', '36m', '60m'];
function savedPeriod(): PeriodKey {
  const v = typeof localStorage === 'undefined' ? null : localStorage.getItem('fa-period');
  return PERIOD_KEYS.includes(v as PeriodKey) ? (v as PeriodKey) : '30d';
}
/** Selected period, shared by every tab of a site and remembered between visits. */
export const period = writable<PeriodKey>(savedPeriod());
period.subscribe((v) => {
  if (typeof localStorage !== 'undefined') localStorage.setItem('fa-period', v);
});
