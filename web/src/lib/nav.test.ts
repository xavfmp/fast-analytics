import { describe, expect, it } from 'vitest';
import { hrefFor, matchSiteRoute } from './nav';

describe('nav', () => {
  it('builds links that keep filters', () => {
    expect(hrefFor({ kind: 'site', id: 3 }, 'overview', {})).toBe('#/site/3');
    expect(hrefFor({ kind: 'site', id: 3 }, 'pages', { country: 'FR' })).toBe('#/site/3/pages?filters=country%3AFR');
    expect(hrefFor({ kind: 'public', token: 'a b' }, 'devices', {})).toBe('#/public/a%20b/devices');
  });
  it('matches site and public routes', () => {
    expect(matchSiteRoute('/site/12/sources')).toEqual({ source: { kind: 'site', id: 12 }, tab: 'sources' });
    expect(matchSiteRoute('/site/12')).toEqual({ source: { kind: 'site', id: 12 }, tab: 'overview' });
    expect(matchSiteRoute('/site/12/bogus')?.tab).toBe('overview');
    expect(matchSiteRoute('/public/tok_en-1/locations')).toEqual({ source: { kind: 'public', token: 'tok_en-1' }, tab: 'locations' });
    expect(matchSiteRoute('/login')).toBeNull();
  });
  it('knows the live tab for sites and public links', () => {
    expect(matchSiteRoute('/site/4/live')).toEqual({ source: { kind: 'site', id: 4 }, tab: 'live' });
    expect(matchSiteRoute('/public/tok/live')?.tab).toBe('live');
    expect(hrefFor({ kind: 'site', id: 4 }, 'live', { country: 'FR' })).toBe('#/site/4/live?filters=country%3AFR');
  });
  it('never exposes settings through a public link', () => {
    expect(matchSiteRoute('/public/tok/settings')?.tab).toBe('overview');
  });
});
