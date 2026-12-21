import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError, api, setUnauthorizedHandler, siteUrl, statsUrl } from './api';

const fetchMock = vi.fn();
let unauthorized: ReturnType<typeof vi.fn>;

function reply(status: number, body?: unknown) {
  fetchMock.mockResolvedValueOnce({
    ok: status >= 200 && status < 300,
    status,
    statusText: 'x',
    json: async () => body,
  });
}

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock);
  unauthorized = vi.fn();
  setUnauthorizedHandler(unauthorized as unknown as () => void);
});
afterEach(() => {
  fetchMock.mockReset();
  vi.unstubAllGlobals();
});

describe('api', () => {
  it('adds the CSRF header and JSON body', async () => {
    reply(200, { ok: 1 });
    await api('POST', '/api/x', { a: 1 });
    const [, init] = fetchMock.mock.calls[0];
    expect(init.headers['X-Requested-With']).toBe('fa');
    expect(init.headers['Content-Type']).toBe('application/json');
    expect(init.body).toBe('{"a":1}');
    expect(init.credentials).toBe('same-origin');
  });

  it('sends the CSRF header on GET too and omits the body', async () => {
    reply(200, []);
    await api('GET', '/api/sites');
    const [, init] = fetchMock.mock.calls[0];
    expect(init.headers['X-Requested-With']).toBe('fa');
    expect(init.body).toBeUndefined();
  });

  it('throws ApiError with the server message and redirects on 401', async () => {
    reply(401, { error: 'authentication required' });
    await expect(api('GET', '/api/sites')).rejects.toMatchObject({ status: 401, raw: 'authentication required', message: 'Authentification requise.' });
    expect(unauthorized).toHaveBeenCalledTimes(1);
  });

  it('does not redirect on 401 from auth or public endpoints', async () => {
    reply(401, { error: 'bad' });
    await expect(api('POST', '/api/auth/login', {})).rejects.toBeInstanceOf(ApiError);
    reply(401, { error: 'bad' });
    await expect(api('GET', '/api/auth/me')).rejects.toBeInstanceOf(ApiError);
    expect(unauthorized).not.toHaveBeenCalled();
  });

  it('returns undefined on 204', async () => {
    reply(204);
    expect(await api('DELETE', '/api/tokens/1')).toBeUndefined();
  });
});

describe('url builders', () => {
  it('builds authenticated and public stats urls', () => {
    expect(statsUrl({ kind: 'site', id: 3 }, 'summary', { interval: 'day' })).toBe('/api/stats/summary?interval=day&site=3');
    expect(statsUrl({ kind: 'public', token: 'a/b' }, 'realtime')).toBe('/api/public/a%2Fb/stats/realtime');
    expect(siteUrl({ kind: 'public', token: 't' })).toBe('/api/public/t/site');
  });
});
