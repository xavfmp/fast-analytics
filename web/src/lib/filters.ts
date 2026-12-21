import { tk } from './i18n';
export const FILTER_KEYS = [
  'path', 'referrer', 'country', 'region', 'city', 'asn', 'browser', 'os', 'device_type',
  'utm_source', 'utm_medium', 'utm_campaign',
] as const;
export type FilterKey = (typeof FILTER_KEYS)[number];
export type Filters = Record<string, string>;

const MAX_FILTERS = 10; // same cap as the API

export const DIM_LABELS: Record<string, string> = {
  path: tk('Page'), referrer: tk('Source'), country: tk('Pays'), region: tk('Région'), city: tk('Ville'), asn: tk('FAI'),
  browser: tk('Navigateur'), os: tk('Système'), device_type: tk('Appareil'),
  utm_source: tk('UTM source'), utm_medium: tk('UTM medium'), utm_campaign: tk('UTM campagne'),
};

/** Parses "country:FR,path:/a%2Cb" (values percent-encoded). Unknown keys and empty values are dropped. */
export function parseFilters(raw: string): Filters {
  const out: Filters = {};
  for (const part of raw.split(',')) {
    if (!part || Object.keys(out).length >= MAX_FILTERS) continue;
    const i = part.indexOf(':');
    if (i <= 0) continue;
    const key = part.slice(0, i);
    if (!(FILTER_KEYS as readonly string[]).includes(key)) continue;
    let value: string;
    try {
      value = decodeURIComponent(part.slice(i + 1));
    } catch {
      continue;
    }
    if (value) out[key] = value;
  }
  return out;
}

export function serializeFilters(f: Filters): string {
  return Object.entries(f)
    .filter(([k, v]) => v && (FILTER_KEYS as readonly string[]).includes(k))
    .map(([k, v]) => `${k}:${encodeURIComponent(v)}`)
    .join(',');
}

export function withFilter(f: Filters, key: string, value: string): Filters {
  return { ...f, [key]: value };
}

export function withoutFilter(f: Filters, key: string): Filters {
  const { [key]: _removed, ...rest } = f;
  return rest;
}
