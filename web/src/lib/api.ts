import { get as currentLocale } from 'svelte/store';
import { locale, serverMessage } from './i18n';

export class ApiError extends Error {
  status: number;
  /** The server's English message, for logic; `message` is the one to show. */
  raw: string;
  constructor(status: number, message: string, raw = message) {
    super(message);
    this.status = status;
    this.raw = raw;
  }
}

let onUnauthorized: () => void = () => {
  if (typeof window !== 'undefined') window.location.hash = '#/login';
};

export function setUnauthorizedHandler(fn: () => void) {
  onUnauthorized = fn;
}

// A 401 on these paths is an expected answer, not an expired session.
const quiet = (path: string) => path.startsWith('/api/auth/') || path.startsWith('/api/public/');

export async function api<T = unknown>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { 'X-Requested-With': 'fa', 'Accept-Language': currentLocale(locale) };
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  const res = await fetch(path, {
    method,
    headers,
    credentials: 'same-origin',
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) {
    if (res.status === 401 && !quiet(path)) onUnauthorized();
    let msg = res.statusText;
    try {
      const j = await res.json();
      if (j && typeof j.error === 'string') msg = j.error;
    } catch {
      /* no JSON body */
    }
    throw new ApiError(res.status, serverMessage(msg), msg);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

export const get = <T = unknown>(path: string) => api<T>('GET', path);
export const post = <T = unknown>(path: string, body?: unknown) => api<T>('POST', path, body ?? {});
export const patch = <T = unknown>(path: string, body: unknown) => api<T>('PATCH', path, body);
export const del = <T = unknown>(path: string) => api<T>('DELETE', path);

export type Source = { kind: 'site'; id: number } | { kind: 'public'; token: string };

export function statsUrl(src: Source, name: 'summary' | 'breakdown' | 'cities' | 'realtime' | 'live' | 'bots', params: Record<string, string> = {}): string {
  const q = new URLSearchParams(params);
  if (src.kind === 'site') {
    q.set('site', String(src.id));
    return `/api/stats/${name}?${q}`;
  }
  const qs = q.toString();
  return `/api/public/${encodeURIComponent(src.token)}/stats/${name}${qs ? '?' + qs : ''}`;
}

export function siteUrl(src: Source): string {
  return src.kind === 'site' ? `/api/sites/${src.id}` : `/api/public/${encodeURIComponent(src.token)}/site`;
}
