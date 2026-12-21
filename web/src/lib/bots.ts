import { intlTag, tk, tr } from './i18n';

export interface BotRow {
  bot: string;
  category: string;
  hits: number;
  as_org: string;
  user_agent: string;
  first_seen: string;
  last_seen: string;
}

/** Display order and French names of the robot categories. */
export const BOT_CATEGORIES: { key: string; label: string; hint: string }[] = [
  { key: 'search', label: tk('Moteurs de recherche'), hint: tk('Google, Bing, DuckDuckGo, Baidu, Yandex…') },
  { key: 'ai', label: tk('IA'), hint: tk('ChatGPT, Meta AI, Claude, Perplexity, Common Crawl…') },
  { key: 'seo', label: tk('SEO et données'), hint: tk('Ahrefs, Semrush, Majestic…') },
  { key: 'social', label: tk('Réseaux sociaux'), hint: tk('Aperçus de liens de Facebook, X, Slack, WhatsApp…') },
  { key: 'scanner', label: tk('Scanners'), hint: tk('Censys, Shodan, Nuclei, Palo Alto Expanse…') },
  { key: 'monitor', label: tk('Surveillance'), hint: tk('UptimeRobot, Pingdom, Lighthouse…') },
  { key: 'feed', label: tk('Flux RSS'), hint: tk('Feedly, Inoreader…') },
  { key: 'tool', label: tk('Outils et scripts'), hint: tk('curl, python-requests, navigateurs sans écran…') },
  { key: 'datacenter', label: tk('Datacenters'), hint: tk('Navigateurs venant d’hébergeurs (AWS, OVH, Hetzner…)') },
  { key: 'other', label: tk('Autres robots'), hint: tk('Robots connus d’un autre type') },
  { key: 'unknown', label: tk('Non identifiés'), hint: tk('Robots dont le nom est inconnu') },
];

export function categoryLabel(key: string): string {
  const c = BOT_CATEGORIES.find((c) => c.key === key);
  return c ? tr(c.label) : key;
}

/** Hit totals per category, in display order, categories without hits left out. */
export function totalsByCategory(rows: BotRow[]): { key: string; label: string; hits: number }[] {
  const sums = new Map<string, number>();
  for (const r of rows) sums.set(r.category, (sums.get(r.category) ?? 0) + r.hits);
  const known = BOT_CATEGORIES.filter((c) => sums.has(c.key)).map((c) => ({ key: c.key, label: tr(c.label), hits: sums.get(c.key)! }));
  const extra = [...sums.keys()].filter((k) => !BOT_CATEGORIES.some((c) => c.key === k)).map((k) => ({ key: k, label: k, hits: sums.get(k)! }));
  return [...known, ...extra];
}

/** "à l'instant", "il y a 5 min", "il y a 3 h", "il y a 2 j" (and English equivalents), otherwise the date. */
export function relativeTime(iso: string, now = new Date()): string {
  const t = new Date(iso);
  const s = Math.round((now.getTime() - t.getTime()) / 1000);
  if (!Number.isFinite(s)) return '';
  if (s < 60) return tr("à l'instant");
  if (s < 3600) return tr('il y a {n} min', { n: Math.floor(s / 60) });
  if (s < 86400) return tr('il y a {n} h', { n: Math.floor(s / 3600) });
  if (s < 30 * 86400) return tr('il y a {n} j', { n: Math.floor(s / 86400) });
  return t.toLocaleDateString(intlTag(), { day: 'numeric', month: 'short', year: 'numeric' });
}
