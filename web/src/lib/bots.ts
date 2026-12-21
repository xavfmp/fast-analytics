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
  { key: 'search', label: 'Moteurs de recherche', hint: 'Google, Bing, DuckDuckGo, Baidu, Yandex…' },
  { key: 'ai', label: 'IA', hint: 'ChatGPT, Meta AI, Claude, Perplexity, Common Crawl…' },
  { key: 'seo', label: 'SEO et données', hint: 'Ahrefs, Semrush, Majestic…' },
  { key: 'social', label: 'Réseaux sociaux', hint: 'Aperçus de liens de Facebook, X, Slack, WhatsApp…' },
  { key: 'scanner', label: 'Scanners', hint: 'Censys, Shodan, Nuclei, Palo Alto Expanse…' },
  { key: 'monitor', label: 'Surveillance', hint: 'UptimeRobot, Pingdom, Lighthouse…' },
  { key: 'feed', label: 'Flux RSS', hint: 'Feedly, Inoreader…' },
  { key: 'tool', label: 'Outils et scripts', hint: 'curl, python-requests, navigateurs sans écran…' },
  { key: 'datacenter', label: 'Datacenters', hint: 'Navigateurs venant d’hébergeurs (AWS, OVH, Hetzner…)' },
  { key: 'other', label: 'Autres robots', hint: 'Robots connus d’un autre type' },
  { key: 'unknown', label: 'Non identifiés', hint: 'Robots dont le nom est inconnu' },
];

export function categoryLabel(key: string): string {
  return BOT_CATEGORIES.find((c) => c.key === key)?.label ?? key;
}

/** Hit totals per category, in display order, categories without hits left out. */
export function totalsByCategory(rows: BotRow[]): { key: string; label: string; hits: number }[] {
  const sums = new Map<string, number>();
  for (const r of rows) sums.set(r.category, (sums.get(r.category) ?? 0) + r.hits);
  const known = BOT_CATEGORIES.filter((c) => sums.has(c.key)).map((c) => ({ key: c.key, label: c.label, hits: sums.get(c.key)! }));
  const extra = [...sums.keys()].filter((k) => !BOT_CATEGORIES.some((c) => c.key === k)).map((k) => ({ key: k, label: k, hits: sums.get(k)! }));
  return [...known, ...extra];
}

/** "à l'instant", "il y a 5 min", "il y a 3 h", "il y a 2 j", otherwise the date. */
export function relativeTime(iso: string, now = new Date()): string {
  const t = new Date(iso);
  const s = Math.round((now.getTime() - t.getTime()) / 1000);
  if (!Number.isFinite(s)) return '';
  if (s < 60) return "à l'instant";
  if (s < 3600) return `il y a ${Math.floor(s / 60)} min`;
  if (s < 86400) return `il y a ${Math.floor(s / 3600)} h`;
  if (s < 30 * 86400) return `il y a ${Math.floor(s / 86400)} j`;
  return t.toLocaleDateString('fr-FR', { day: 'numeric', month: 'short', year: 'numeric' });
}
