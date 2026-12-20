import { describe, expect, it } from 'vitest';
import { isFilterable, valueLabel } from './labels';

describe('valueLabel', () => {
  it('names empty values by dimension', () => {
    expect(valueLabel('referrer', '')).toBe('Direct / inconnu');
    expect(valueLabel('city', '')).toBe('Inconnu');
  });
  it('translates country codes and device types', () => {
    expect(valueLabel('country', 'FR')).toBe('France');
    expect(valueLabel('device_type', 'mobile')).toBe('Mobile');
    expect(valueLabel('device_type', 'weird')).toBe('weird');
  });
  it('shows the organisation of an ASN when known', () => {
    expect(valueLabel('asn', '3215', 'Orange S.A.')).toBe('Orange S.A. (AS3215)');
    expect(valueLabel('asn', '3215')).toBe('AS3215');
  });
  it('treats ASN 0 as unknown', () => {
    expect(valueLabel('asn', '0')).toBe('Inconnu');
    expect(isFilterable({ value: '0', visitors: 1, views: 1 })).toBe(false);
  });
  it('keeps unknown country codes as they are', () => {
    expect(valueLabel('country', 'zz9!')).toBe('zz9!');
  });
});

describe('isFilterable', () => {
  it('rejects empty values only', () => {
    expect(isFilterable({ value: '', visitors: 1, views: 1 })).toBe(false);
    expect(isFilterable({ value: '/a', visitors: 1, views: 1 })).toBe(true);
  });
});
describe('valueLabel for regions', () => {
  it('translates the English names DB-IP gives for French regions', () => {
    expect(valueLabel('region', 'Brittany')).toBe('Bretagne');
    expect(valueLabel('region', 'Normandy')).toBe('Normandie');
    expect(valueLabel('region', 'New Aquitaine')).toBe('Nouvelle-Aquitaine');
  });
  it('leaves names that are already French untouched', () => {
    expect(valueLabel('region', 'Île-de-France')).toBe('Île-de-France');
    expect(valueLabel('region', 'Hauts-de-France')).toBe('Hauts-de-France');
  });
  it('translates common foreign regions and keeps unknown ones as is', () => {
    expect(valueLabel('region', 'Wallonia')).toBe('Wallonie');
    expect(valueLabel('region', 'North Rhine-Westphalia')).toBe('Rhénanie-du-Nord-Westphalie');
    expect(valueLabel('region', 'Somewhere Else')).toBe('Somewhere Else');
  });
  it('does not translate other dimensions and still labels empty values', () => {
    expect(valueLabel('city', 'Brittany')).toBe('Brittany');
    expect(valueLabel('region', '')).toBe('Inconnu');
  });
});
