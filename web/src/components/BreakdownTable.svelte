<script lang="ts">
  import { untrack } from 'svelte';
  import Inbox from '@lucide/svelte/icons/inbox';
  import ListFilter from '@lucide/svelte/icons/list-filter';
  import Skeleton from './Skeleton.svelte';
  import ValueIcon from './ValueIcon.svelte';
  import { ApiError, get, statsUrl, type Source } from '../lib/api';
  import { serializeFilters, type Filters } from '../lib/filters';
  import { formatNumber } from '../lib/format';
  import { isFilterable, valueLabel } from '../lib/labels';
  import { t, tr } from '../lib/i18n';
  import { computeRange } from '../lib/period';
  import type { PeriodKey, Row } from '../lib/types';

  let { source, dim: firstDim, title, period, filters, onfilter, limit = 10, tabs, hint }: {
    source: Source; dim: string; title: string; period: PeriodKey; filters: Filters;
    onfilter: (dim: string, value: string) => void; limit?: number;
    /** several dimensions in one card, switched by a small segmented control */
    tabs?: { dim: string; title: string }[];
    /** shown instead of the list while every value is unknown */
    hint?: string;
  } = $props();

  let sel = $state<string | null>(null);
  const dim = $derived(sel ?? firstDim);

  let rows = $state<Row[]>([]);
  let loading = $state(true);
  let error = $state('');
  let expanded = $state(false);
  let seq = 0;
  const noData = $derived(!!hint && !loading && !error && rows.every((r) => !isFilterable(r)));

  async function load(src: Source, d: string, p: PeriodKey, f: string, lim: number) {
    const mine = ++seq;
    loading = true;
    error = '';
    try {
      const r = computeRange(p);
      const params: Record<string, string> = { dim: d, from: r.from.toISOString(), to: r.to.toISOString(), limit: String(lim) };
      if (f) params.filters = f;
      const res = await get<Row[]>(statsUrl(src, 'breakdown', params));
      if (mine === seq) rows = res;
    } catch (e) {
      if (mine === seq) error = e instanceof ApiError ? e.message : tr('Chargement impossible');
    } finally {
      if (mine === seq) loading = false;
    }
  }

  $effect(() => {
    const a = [source, dim, period, serializeFilters(filters), expanded ? 50 : limit] as const;
    untrack(() => load(a[0], a[1], a[2], a[3], a[4]));
  });

  const max = $derived(Math.max(1, ...rows.map((r) => r.visitors)));
</script>

<section class="card box" class:dim={loading && rows.length > 0}>
  <header class="top">
    {#if tabs}
      <div class="seg" role="group" aria-label={$t(title)}>
        {#each tabs as tb (tb.dim)}
          <button type="button" class:on={dim === tb.dim} aria-pressed={dim === tb.dim} onclick={() => { sel = tb.dim; expanded = false; }}>{$t(tb.title)}</button>
        {/each}
      </div>
    {:else}<h2>{$t(title)}</h2>{/if}
    <span class="col muted">{$t('Visiteurs')}</span>
  </header>
  {#if error}
    <p class="error" role="alert">{error}</p>
  {:else if loading && !rows.length}
    <div class="sk" aria-hidden="true">
      {#each [92, 74, 58, 40, 28].slice(0, Math.min(limit, 5)) as w (w)}
        <div class="skrow"><Skeleton w="20px" h="20px" r="6px" /><Skeleton w="{w}%" h="14px" /></div>
      {/each}
    </div>
  {:else if noData}
    <div class="empty hint">
      <Inbox size={22} />
      <span class="muted">{$t(hint ?? '')}</span>
    </div>
  {:else if !rows.length}
    <div class="empty">
      <Inbox size={22} />
      <span class="muted">{$t('Aucune donnée sur cette période.')}</span>
    </div>
  {:else}
    <ul>
      {#each rows as r, i (r.value)}
        <li style:--d="{Math.min(i, 12) * 28}ms">
          <span class="bar" style:width="{(r.visitors / max) * 100}%"></span>
          <ValueIcon {dim} value={r.value} />
          {#if isFilterable(r) && filters[dim] !== r.value}
            <button class="lnk" title={$t('Filtrer sur « {name} »', { name: valueLabel(dim, r.value, r.label) })} onclick={() => onfilter(dim, r.value)}>
              <span class="t">{valueLabel(dim, r.value, r.label)}</span><ListFilter size={13} class="hint" />
            </button>
          {:else}
            <span class="lnk static" class:muted={!isFilterable(r)} title={valueLabel(dim, r.value, r.label)}><span class="t">{valueLabel(dim, r.value, r.label)}</span></span>
          {/if}
          <span class="num" title={$t('{n} page vue|{n} pages vues', { n: r.views })}>{formatNumber(r.visitors)}</span>
        </li>
      {/each}
    </ul>
    {#if !expanded && rows.length >= limit}
      <button class="more" onclick={() => (expanded = true)}>{$t('Voir plus')}</button>
    {/if}
  {/if}
</section>

<style>
  .box { padding: 14px 8px 8px; min-width: 0; transition: opacity var(--dur); }
  .box.dim { opacity: 0.65; }
  .top { display: flex; justify-content: space-between; align-items: baseline; padding: 0 10px 8px; }
  h2 { font-size: 14px; }
  .col { font-size: 12px; }
  .seg { display: inline-flex; gap: 2px; padding: 2px; border-radius: var(--r-sm); background: var(--wash); }
  .seg button { border: 0; background: none; padding: 3px 10px; border-radius: 6px; font-size: 13px; font-weight: 500; color: var(--ink-2); cursor: pointer; transition: background var(--dur), color var(--dur); }
  .seg button:hover { color: var(--ink); }
  .seg button.on { background: var(--surface); color: var(--ink); box-shadow: var(--shadow-sm); }
  .box:has(.hint) { display: flex; flex-direction: column; }
  .hint { flex: 1; align-content: center; padding: 24px 18px; text-align: center; max-width: 34ch; margin: 0 auto; font-size: 13.5px; line-height: 1.5; }
  ul { list-style: none; margin: 0; padding: 0; }
  li { position: relative; display: flex; align-items: center; gap: 10px; height: 34px; padding: 0 10px; border-radius: var(--r-sm); isolation: isolate; }
  li:hover { background: var(--wash); }
  .bar { position: absolute; left: 0; top: 3px; bottom: 3px; border-radius: 6px; background: var(--accent-soft); z-index: -1; transform-origin: left; animation: grow 420ms var(--ease) both; animation-delay: var(--d); }
  @keyframes grow { from { transform: scaleX(0); } }
  .lnk { flex: 1; min-width: 0; display: flex; align-items: center; gap: 6px; border: 0; background: none; padding: 0; text-align: left; cursor: pointer; font-size: 14px; color: var(--ink); }
  .t { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .lnk :global(.hint) { opacity: 0; color: var(--accent); flex: none; transition: opacity var(--dur); }
  button.lnk:hover { color: var(--accent); }
  li:hover .lnk :global(.hint), button.lnk:focus-visible :global(.hint) { opacity: 1; }
  .lnk.static { cursor: default; }
  .num { font-size: 14px; font-weight: 550; min-width: 40px; text-align: right; }
  .more { margin: 4px 0 2px 10px; border: 0; background: none; color: var(--accent); cursor: pointer; padding: 4px 8px; border-radius: var(--r-sm); font-size: 13.5px; font-weight: 500; }
  .more:hover { background: var(--accent-soft); }
  .sk { display: grid; gap: 8px; padding: 4px 10px 10px; }
  .skrow { display: flex; align-items: center; gap: 10px; height: 26px; }
  .empty { display: grid; justify-items: center; gap: 6px; padding: 22px 0 18px; color: var(--ink-3); font-size: 13.5px; }
  .error { margin: 6px 10px; }
</style>
