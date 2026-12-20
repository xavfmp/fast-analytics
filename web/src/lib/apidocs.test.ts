import { describe, expect, it } from 'vitest';
import { DIMENSIONS, ENDPOINTS, curlExample } from './apidocs';

describe('api documentation data', () => {
  it('lists every endpoint once', () => {
    const keys = ENDPOINTS.map((e) => `${e.method} ${e.path}`);
    expect(new Set(keys).size).toBe(keys.length);
  });
  it('documents all twelve dimensions the API accepts', () => {
    expect(DIMENSIONS.map((d) => d.name).sort()).toEqual(
      ['asn', 'browser', 'city', 'country', 'device_type', 'os', 'path', 'referrer', 'region', 'utm_campaign', 'utm_medium', 'utm_source'].sort(),
    );
  });
  it('builds a GET example with the token header and no CSRF header', () => {
    const c = curlExample('https://x.test', { method: 'GET', path: '/api/sites', title: '', desc: '' });
    expect(c).toContain("curl -H 'Authorization: Bearer $TOKEN'");
    expect(c).toContain("'https://x.test/api/sites'");
    expect(c).not.toContain('X-Requested-With');
  });
  it('builds a POST example with a JSON body and the right method', () => {
    const c = curlExample('https://x.test', { method: 'POST', path: '/api/sites', title: '', desc: '', body: '{"domain":"a.fr"}' });
    expect(c).toContain('-X POST');
    expect(c).toContain("-H 'Content-Type: application/json'");
    expect(c).toContain(`-d '{"domain":"a.fr"}'`);
  });
  it('keeps path parameters and query strings in the example URL', () => {
    const c = curlExample('https://x.test', { method: 'GET', path: '/api/stats/breakdown', query: 'site=1&dim=country', title: '', desc: '' });
    expect(c).toContain("'https://x.test/api/stats/breakdown?site=1&dim=country'");
  });
});
