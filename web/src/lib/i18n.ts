import { derived, get, writable } from 'svelte/store';
import { en } from './locales/en';
import { serverErrorsFr } from './locales/errors';

export type Locale = 'fr' | 'en';
export const LOCALES: { code: Locale; label: string }[] = [
  { code: 'fr', label: 'Français' },
  { code: 'en', label: 'English' },
];

const KEY = 'fa-lang';

/** The saved choice, else the browser's language: French for French browsers, English otherwise. */
export function detectLocale(saved: string | null, browser: string | undefined): Locale {
  if (saved === 'fr' || saved === 'en') return saved;
  return (browser ?? '').toLowerCase().startsWith('fr') ? 'fr' : 'en';
}

export const locale = writable<Locale>(
  detectLocale(typeof localStorage === 'undefined' ? null : localStorage.getItem(KEY), typeof navigator === 'undefined' ? undefined : navigator.language),
);
locale.subscribe((l) => {
  if (typeof localStorage !== 'undefined') localStorage.setItem(KEY, l);
  if (typeof document !== 'undefined') document.documentElement.lang = l;
});

export type Params = Record<string, string | number>;

/**
 * French is the source language: the key is the French text. English comes from
 * the dictionary and falls back to the key. "{name}" is replaced by a parameter;
 * "singular|plural" picks a side from the numeric parameter {n}.
 */
export function translate(l: Locale, key: string, params?: Params): string {
  let s = l === 'fr' ? key : (en[key] ?? key);
  if (s.includes('|') && params && typeof params.n === 'number') {
    const [one, other] = s.split('|');
    s = new Intl.PluralRules(l).select(params.n) === 'one' ? one : other;
  }
  if (params) s = s.replace(/\{(\w+)\}/g, (m, k: string) => (k in params ? String(params[k]) : m));
  return s;
}

/** Reactive translator for templates: `{$t('Vos sites')}`. */
export const t = derived(locale, (l) => (key: string, params?: Params) => translate(l, key, params));

/** Translator for plain code, evaluated with the current language. */
export function tr(key: string, params?: Params): string {
  return translate(get(locale), key, params);
}

/** Marks a French string for translation without translating it yet (labels kept in data tables). */
export const tk = (key: string): string => key;

/** Server messages are English; shown in French when the interface is. */
export function serverMessage(msg: string): string {
  return get(locale) === 'fr' ? (serverErrorsFr[msg] ?? msg) : msg;
}

/** BCP 47 tag for Intl formatting: French stays fr-FR, English uses the day-first en-GB. */
export function intlTag(l: Locale = get(locale)): string {
  return l === 'fr' ? 'fr-FR' : 'en-GB';
}

export function setLocale(l: Locale) {
  locale.set(l);
}
