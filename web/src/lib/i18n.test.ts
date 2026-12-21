import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { beforeEach, describe, expect, it } from 'vitest';
import { detectLocale, locale, serverMessage, translate } from './i18n';
import { en } from './locales/en';
import { serverErrorsFr } from './locales/errors';

function walk(dir: string, out: string[] = []): string[] {
  for (const n of readdirSync(dir)) {
    const p = join(dir, n);
    if (statSync(p).isDirectory()) walk(p, out);
    else out.push(p);
  }
  return out;
}

const unq = (lit: string) =>
  lit.slice(1, -1).replace(/\\'/g, "'").replace(/\\"/g, '"').replace(/\\u00a0/g, '\u00a0').replace(/\\\\/g, '\\').replace(/\\n/g, '\n');

/** Every French string the interface passes to $t(), tr() or tk(). */
function usedKeys(): Set<string> {
  const re = /(?:\$t|\btr|\btk)\(\s*('(?:[^'\\]|\\.)*'|"(?:[^"\\]|\\.)*")/g;
  const keys = new Set<string>();
  for (const f of walk('src')) {
    if (!/\.(svelte|ts)$/.test(f) || /\.test\.ts$|locales|i18n\.ts$|test-setup\.ts$/.test(f)) continue;
    for (const m of readFileSync(f, 'utf8').matchAll(re)) keys.add(unq(m[1]));
  }
  return keys;
}

const placeholders = (s: string) => (s.match(/\{\w+\}/g) ?? []).sort().join(',');
const tags = (s: string) => (s.match(/<\/?\w+/g) ?? []).join(',');

describe('translations', () => {
  it('has an English text for every French string used in the interface', () => {
    const missing = [...usedKeys()].filter((k) => !(k in en));
    expect(missing).toEqual([]);
  });
  it('has no English text left over for a string that is gone', () => {
    const used = usedKeys();
    expect(Object.keys(en).filter((k) => !used.has(k))).toEqual([]);
  });
  it('keeps placeholders, plural forms and markup identical in both languages', () => {
    for (const [k, v] of Object.entries(en)) {
      expect(placeholders(v), k).toBe(placeholders(k));
      expect(v.split('|').length, k).toBe(k.split('|').length);
      expect(tags(v), k).toBe(tags(k));
    }
  });
  it('words every error message the server sends in French', () => {
    const re = /(?:writeErr\(w, [^,]+|deny\(w, [^,]+), "((?:[^"\\]|\\.)*)"/g;
    const missing: string[] = [];
    for (const f of walk('../internal')) {
      if (!f.endsWith('.go') || f.endsWith('_test.go')) continue;
      for (const m of readFileSync(f, 'utf8').matchAll(re)) if (m[1] !== 'missing ' && !(m[1] in serverErrorsFr)) missing.push(m[1]); // the CSRF header message carries the header name
    }
    expect(missing).toEqual([]);
  });
});

describe('translate', () => {
  it('returns the French source for fr and the dictionary for en', () => {
    expect(translate('fr', 'Vos sites')).toBe('Vos sites');
    expect(translate('en', 'Vos sites')).toBe(en['Vos sites']);
    expect(translate('en', 'texte inconnu')).toBe('texte inconnu');
  });
  it('fills parameters and picks singular or plural', () => {
    expect(translate('fr', '{n} site suivi|{n} sites suivis', { n: 1 })).toBe('1 site suivi');
    expect(translate('fr', '{n} site suivi|{n} sites suivis', { n: 3 })).toBe('3 sites suivis');
    expect(translate('en', '{n} site suivi|{n} sites suivis', { n: 1 })).toBe('1 site tracked');
    expect(translate('en', '{n} site suivi|{n} sites suivis', { n: 2 })).toBe('2 sites tracked');
    expect(translate('en', 'Installer sur {domain}', { domain: 'a.fr' })).toBe('Install on a.fr');
  });
  it('leaves braces alone when no parameter is given', () => {
    expect(translate('en', 'Une erreur renvoie un code HTTP et un corps JSON <code>{"error":"message"}</code>.')).toContain('{"error":"message"}');
  });
});

describe('locale choice', () => {
  it('follows a saved choice, else the browser language', () => {
    expect(detectLocale('en', 'fr-FR')).toBe('en');
    expect(detectLocale(null, 'fr-BE')).toBe('fr');
    expect(detectLocale(null, 'de-DE')).toBe('en');
    expect(detectLocale('xx', 'fr')).toBe('fr');
    expect(detectLocale(null, undefined)).toBe('en');
  });
});

describe('server messages', () => {
  beforeEach(() => locale.set('fr'));
  it('translates known messages in French and keeps unknown ones', () => {
    expect(serverMessage('not found')).toBe('Introuvable.');
    expect(serverMessage('something new')).toBe('something new');
    locale.set('en');
    expect(serverMessage('not found')).toBe('not found');
  });
});
