import { describe, expect, it } from 'vitest';
import { parseFilters, serializeFilters, withFilter, withoutFilter } from './filters';

describe('filters', () => {
  it('round-trips values containing ":" and ","', () => {
    const f = { path: '/a,b:c?x=1', country: 'FR' };
    const s = serializeFilters(f);
    expect(s).not.toMatch(/,.*,/); // exactly one separator between the two filters
    expect(parseFilters(s)).toEqual(f);
  });
  it('encodes spaces and unicode', () => {
    const f = { city: 'Saint-Étienne', utm_campaign: 'spring sale' };
    expect(parseFilters(serializeFilters(f))).toEqual(f);
  });
  it('ignores empty values and unknown keys', () => {
    expect(parseFilters('country:,visitor:1,path:/x')).toEqual({ path: '/x' });
    expect(serializeFilters({ country: '', bogus: 'x', os: 'Linux' })).toBe('os:Linux');
  });
  it('ignores malformed parts and bad escapes', () => {
    expect(parseFilters('nocolon,:x,path:%E0%A4%A,os:Mac')).toEqual({ os: 'Mac' });
    expect(parseFilters('')).toEqual({});
  });
  it('never carries more than ten filters', () => {
    const all = 'path:a,referrer:b,country:c,region:d,city:e,asn:f,browser:g,os:h,device_type:i,utm_source:j,utm_medium:k,utm_campaign:l';
    expect(Object.keys(parseFilters(all)).length).toBe(10);
  });
  it('adds and removes a filter immutably', () => {
    const f = { country: 'FR' };
    expect(withFilter(f, 'os', 'Linux')).toEqual({ country: 'FR', os: 'Linux' });
    expect(withoutFilter({ country: 'FR', os: 'Linux' }, 'country')).toEqual({ os: 'Linux' });
    expect(f).toEqual({ country: 'FR' });
  });
});
