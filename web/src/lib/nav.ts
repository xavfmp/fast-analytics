import type { Source } from './api';
import { serializeFilters, type Filters } from './filters';

export type Tab = 'overview' | 'live' | 'pages' | 'sources' | 'locations' | 'devices' | 'bots' | 'settings';
export const TABS: { key: Tab; label: string }[] = [
  { key: 'overview', label: "Vue d'ensemble" },
  { key: 'live', label: 'Live' },
  { key: 'pages', label: 'Pages' },
  { key: 'sources', label: 'Sources' },
  { key: 'locations', label: 'Localisation' },
  { key: 'devices', label: 'Appareils' },
  { key: 'bots', label: 'Robots' },
  { key: 'settings', label: 'Réglages' },
];

export function basePath(src: Source): string {
  return src.kind === 'site' ? `/site/${src.id}` : `/public/${encodeURIComponent(src.token)}`;
}

/** Hash link to a tab of a site, carrying the active filters. */
export function hrefFor(src: Source, tab: Tab, filters: Filters): string {
  const f = serializeFilters(filters);
  return '#' + basePath(src) + (tab === 'overview' ? '' : '/' + tab) + (f ? '?filters=' + encodeURIComponent(f) : '');
}

export function isTab(s: string | undefined): s is Tab {
  return !!s && TABS.some((t) => t.key === s);
}

/** Parses /site/12/pages or /public/TOKEN/devices. */
export function matchSiteRoute(path: string): { source: Source; tab: Tab } | null {
  let m = path.match(/^\/site\/(\d+)(?:\/([a-z]+))?$/);
  if (m) return { source: { kind: 'site', id: Number(m[1]) }, tab: isTab(m[2]) ? m[2] : 'overview' };
  m = path.match(/^\/public\/([^/]+)(?:\/([a-z]+))?$/);
  if (m) {
    const tab = isTab(m[2]) && m[2] !== 'settings' ? m[2] : 'overview';
    return { source: { kind: 'public', token: decodeURIComponent(m[1]) }, tab };
  }
  return null;
}
