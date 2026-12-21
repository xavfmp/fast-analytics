<script lang="ts">
  import { untrack } from 'svelte';
  import Inbox from '@lucide/svelte/icons/inbox';
  import Skeleton from './Skeleton.svelte';
  import { ApiError, get, statsUrl, type Source } from '../lib/api';
  import { categoryLabel, relativeTime, totalsByCategory, type BotRow } from '../lib/bots';
  import { formatNumber } from '../lib/format';
  import { intlTag, t, tr } from '../lib/i18n';
  import { computeRange } from '../lib/period';
  import type { PeriodKey } from '../lib/types';

  let { source, period }: { source: Source; period: PeriodKey } = $props();

  let rows = $state<BotRow[]>([]);
  let loading = $state(true);
  let error = $state('');
  let cat = $state<string | null>(null);
  let seq = 0;

  async function load(src: Source, p: PeriodKey) {
    const mine = ++seq;
    loading = true;
    error = '';
    try {
      const r = computeRange(p);
      const res = await get<BotRow[]>(statsUrl(src, 'bots', { from: r.from.toISOString(), to: r.to.toISOString() }));
      if (mine === seq) rows = res;
    } catch (e) {
      if (mine === seq) error = e instanceof ApiError ? e.message : tr('Chargement impossible');
    } finally {
      if (mine === seq) loading = false;
    }
  }

  $effect(() => {
    const a = [source, period] as const;
    untrack(() => load(a[0], a[1]));
  });

  const totals = $derived(totalsByCategory(rows));
  const total = $derived(rows.reduce((n, r) => n + r.hits, 0));
  const shown = $derived(cat ? rows.filter((r) => r.category === cat) : rows);
  const max = $derived(Math.max(1, ...shown.map((r) => r.hits)));
  $effect(() => { if (cat && !totals.some((c) => c.key === cat)) cat = null; });
</script>

<section class="card box" class:dim={loading && rows.length > 0}>
  <header class="top">
    <h2>{$t('Robots')}</h2>
    <span class="muted sub">{$t('{n} passage|{n} passages', { n: total })} · {$t('exclus des statistiques de visiteurs')}</span>
  </header>

  {#if error}
    <p class="error" role="alert">{error}</p>
  {:else if loading && !rows.length}
    <div class="sk" aria-hidden="true">
      {#each [92, 74, 58, 40, 28] as w (w)}
        <div class="skrow"><Skeleton w="{w}%" h="14px" /></div>
      {/each}
    </div>
  {:else if !rows.length}
    <div class="empty">
      <Inbox size={22} />
      <span class="muted">{$t('Aucun robot détecté sur cette période.')}</span>
      <span class="muted note">{$t('Seuls les robots qui exécutent le script de suivi (ou chargent le pixel) sont visibles.')}</span>
    </div>
  {:else}
    <div class="chips" role="group" aria-label={$t('Catégories')}>
      <button type="button" class:on={cat === null} aria-pressed={cat === null} onclick={() => (cat = null)}>{$t('Tous')} <b>{formatNumber(total)}</b></button>
      {#each totals as tot (tot.key)}
        <button type="button" class:on={cat === tot.key} aria-pressed={cat === tot.key} onclick={() => (cat = cat === tot.key ? null : tot.key)}>{tot.label} <b>{formatNumber(tot.hits)}</b></button>
      {/each}
    </div>
    <ul>
      {#each shown as r, i (r.bot + '|' + r.category)}
        <li style:--d="{Math.min(i, 12) * 28}ms">
          <span class="bar" style:width="{(r.hits / max) * 100}%"></span>
          <span class="name" title={r.user_agent}>
            <span class="t">{r.bot}</span>
            {#if !cat}<span class="badge {r.category}">{categoryLabel(r.category)}</span>{/if}
          </span>
          <span class="net muted" title={r.as_org}>{r.as_org}</span>
          <span class="seen muted" title={$t('Premier passage : {date}', { date: new Date(r.first_seen).toLocaleString(intlTag()) })}>{relativeTime(r.last_seen)}</span>
          <span class="num">{formatNumber(r.hits)}</span>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  .box { padding: 14px 8px 10px; min-width: 0; transition: opacity var(--dur); }
  .box.dim { opacity: 0.65; }
  .top { display: flex; justify-content: space-between; align-items: baseline; gap: 12px; flex-wrap: wrap; padding: 0 10px 10px; }
  h2 { font-size: 14px; }
  .sub { font-size: 12.5px; }
  .chips { display: flex; flex-wrap: wrap; gap: 6px; padding: 0 10px 10px; }
  .chips button { border: 1px solid var(--border); background: none; padding: 3px 10px; border-radius: 999px; font-size: 13px; color: var(--ink-2); cursor: pointer; transition: background var(--dur), color var(--dur); }
  .chips button:hover { color: var(--ink); background: var(--wash); }
  .chips button.on { background: var(--accent-soft); color: var(--accent); border-color: transparent; }
  .chips b { font-weight: 600; margin-left: 3px; }
  ul { list-style: none; margin: 0; padding: 0; }
  li { position: relative; display: flex; align-items: center; gap: 12px; min-height: 36px; padding: 0 10px; border-radius: var(--r-sm); isolation: isolate; }
  li:hover { background: var(--wash); }
  .bar { position: absolute; left: 0; top: 3px; bottom: 3px; border-radius: 6px; background: var(--accent-soft); z-index: -1; transform-origin: left; animation: grow 420ms var(--ease) both; animation-delay: var(--d); }
  @keyframes grow { from { transform: scaleX(0); } }
  .name { flex: 1 1 0; min-width: 0; display: flex; align-items: center; gap: 8px; font-size: 14px; }
  .t { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .badge { flex: none; font-size: 11.5px; padding: 1px 7px; border-radius: 999px; background: var(--wash); color: var(--ink-2); }
  .badge.ai { background: var(--accent-soft); color: var(--accent); }
  .badge.scanner { color: var(--down); }
  .net { flex: 0 1 170px; min-width: 0; font-size: 12.5px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .seen { flex: none; font-size: 12.5px; min-width: 84px; text-align: right; }
  .num { font-size: 14px; font-weight: 550; min-width: 48px; text-align: right; }
  .sk { display: grid; gap: 8px; padding: 4px 10px 10px; }
  .skrow { height: 26px; display: flex; align-items: center; }
  .empty { display: grid; justify-items: center; gap: 6px; padding: 22px 12px 18px; color: var(--ink-3); font-size: 13.5px; text-align: center; }
  .note { font-size: 12.5px; max-width: 46ch; }
  .error { margin: 6px 10px; }
  @media (max-width: 640px) { .net { display: none; } .seen { min-width: 0; } }
</style>
