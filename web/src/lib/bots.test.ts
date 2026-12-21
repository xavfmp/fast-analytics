import { describe, expect, it } from 'vitest';
import { categoryLabel, relativeTime, totalsByCategory, type BotRow } from './bots';

const row = (bot: string, category: string, hits: number): BotRow => ({ bot, category, hits, as_org: '', user_agent: '', first_seen: '', last_seen: '' });

describe('bots', () => {
  it('labels categories and keeps unknown ones as they are', () => {
    expect(categoryLabel('ai')).toBe('IA');
    expect(categoryLabel('weird')).toBe('weird');
  });
  it('sums hits per category in display order', () => {
    const t = totalsByCategory([row('Shodan', 'scanner', 3), row('Googlebot', 'search', 10), row('Bingbot', 'search', 5), row('X', 'new', 1)]);
    expect(t.map((c) => [c.key, c.hits])).toEqual([['search', 15], ['scanner', 3], ['new', 1]]);
  });
  it('words elapsed time in French', () => {
    const now = new Date('2026-12-21T12:00:00Z');
    expect(relativeTime('2026-12-21T11:59:40Z', now)).toBe("à l'instant");
    expect(relativeTime('2026-12-21T11:55:00Z', now)).toBe('il y a 5 min');
    expect(relativeTime('2026-12-21T09:00:00Z', now)).toBe('il y a 3 h');
    expect(relativeTime('2026-12-19T12:00:00Z', now)).toBe('il y a 2 j');
    expect(relativeTime('garbage', now)).toBe('');
  });
});
