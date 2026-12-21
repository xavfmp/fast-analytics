<script lang="ts">
  import { untrack } from 'svelte';
  import BreakdownTable from './BreakdownTable.svelte';
  import Chart from './Chart.svelte';
  import Skeleton from './Skeleton.svelte';
  import KpiCard from './KpiCard.svelte';
  import { ApiError, get, statsUrl, type Source } from '../lib/api';
  import { serializeFilters, type Filters } from '../lib/filters';
  import { formatBucket, formatNumber } from '../lib/format';
  import { t, tk, tr } from '../lib/i18n';
  import { computeRange } from '../lib/period';
  import type { PeriodKey, Pt, SummaryRes } from '../lib/types';

  let { source, period, filters, onfilter, siteTz }: {
    source: Source; period: PeriodKey; filters: Filters; onfilter: (dim: string, value: string) => void; siteTz: string;
  } = $props();

  let summary = $state<SummaryRes | null>(null);
  let loading = $state(true);
  let error = $state('');
  let view = $state<'chart' | 'table'>('chart');
  let seq = 0;

  async function load(src: Source, key: PeriodKey, f: string) {
    const mine = ++seq;
    loading = true;
    error = '';
    try {
      const r = computeRange(key);
      const params: Record<string, string> = { from: r.from.toISOString(), to: r.to.toISOString(), interval: r.interval };
      if (f) params.filters = f;
      const res = await get<SummaryRes>(statsUrl(src, 'summary', params));
      if (mine === seq) summary = res;
    } catch (e) {
      if (mine === seq) error = e instanceof ApiError ? e.message : tr('Impossible de charger les statistiques');
    } finally {
      if (mine === seq) loading = false;
    }
  }

  $effect(() => {
    const a = [source, period, serializeFilters(filters)] as const;
    untrack(() => load(a[0], a[1], a[2]));
  });

  const interval = $derived(computeRange(period).interval);
  const tz = $derived(summary?.timezone ?? siteTz);
  const empty = $derived(!!summary && summary.views === 0 && summary.visitors === 0);
  const points = $derived<Pt[]>((summary?.series ?? []).map((p) => ({ t: new Date(p.t), visitors: p.visitors, views: p.views })));
</script>

{#if error}<p class="error" role="alert">{error}</p>{/if}

<div class="kpis">
  <KpiCard label={$t('Visiteurs')} value={summary?.visitors ?? 0} prev={summary?.previous.visitors ?? 0} loading={summary === null && loading} refreshing={summary !== null && loading} series={points.map((p) => p.visitors)} />
  <KpiCard label={$t('Pages vues')} value={summary?.views ?? 0} prev={summary?.previous.views ?? 0} loading={summary === null && loading} refreshing={summary !== null && loading} series={points.map((p) => p.views)} color="var(--series-2)" />
</div>

<section class="card panel">
  <div class="panel-head">
    <h2>{$t('Évolution')}</h2>
    <div class="toggle" role="group" aria-label={$t('Affichage')}>
      <button class:on={view === 'chart'} aria-pressed={view === 'chart'} onclick={() => (view = 'chart')}>{$t('Graphique')}</button>
      <button class:on={view === 'table'} aria-pressed={view === 'table'} onclick={() => (view = 'table')}>{$t('Tableau')}</button>
    </div>
  </div>
  {#if summary === null && loading}
    <div class="skel"><Skeleton w="100%" h="260px" r="10px" /></div>
  {:else if empty}
    <div class="empty">
      <svg width="56" height="40" viewBox="0 0 56 40" fill="none" aria-hidden="true"><path d="M2 34h52" stroke="var(--axis)" stroke-width="2" stroke-linecap="round"/><path d="M6 28l12-10 10 7 14-16 8 6" stroke="var(--ink-3)" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" stroke-dasharray="1 6"/></svg>
      <b>{$t('Pas encore de visites sur cette période')}</b>
      <span class="muted">{$t('Les chiffres apparaissent dès la première page vue. Essayez une période plus large.')}</span>
    </div>
  {:else if view === 'chart'}
    <Chart {points} {interval} {tz} dim={loading} />
  {:else}
    <div class="tablewrap" class:dim={loading}>
      <table>
        <thead><tr><th>{$t('Période')}</th><th class="num">{$t('Visiteurs')}</th><th class="num">{$t('Pages vues')}</th></tr></thead>
        <tbody>
          {#each points as p (p.t.getTime())}
            <tr><td>{formatBucket(p.t, interval, tz, true)}</td><td class="num">{formatNumber(p.visitors)}</td><td class="num">{formatNumber(p.views)}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
  {#if interval === 'week' || interval === 'month'}
    <p class="note muted">{$t('Les visiteurs sont dédoublonnés sur toute la période : la somme des points peut dépasser le total.')}</p>
  {/if}
</section>

<div class="tops">
  <BreakdownTable {source} dim="path" title={tk('Pages')} {period} {filters} {onfilter} limit={5} />
  <BreakdownTable {source} dim="referrer" title={tk('Sources')} {period} {filters} {onfilter} limit={5} />
  <BreakdownTable {source} dim="country" title={tk('Pays')} {period} {filters} {onfilter} limit={5} />
</div>

<style>
  h2 { font-size: 16px; }
  .kpis { display: grid; grid-template-columns: repeat(auto-fit, minmax(260px, 1fr)); gap: 14px; }
  .panel { padding: 16px 18px 14px; min-width: 0; }
  .panel-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px; }
  .toggle { display: inline-flex; gap: 2px; padding: 3px; border-radius: 9px; background: var(--surface-2); border: 1px solid var(--border); }
  .toggle button { border: 0; background: transparent; padding: 3px 11px; border-radius: 6px; cursor: pointer; color: var(--ink-2); font-size: 13px; font-weight: 500; transition: background var(--dur), color var(--dur); }
  .toggle button:hover { color: var(--ink); }
  .toggle button.on { background: var(--surface); color: var(--ink); box-shadow: var(--shadow-sm), 0 0 0 1px var(--border); }
  .skel { padding: 8px 4px; }
  .empty { display: grid; justify-items: center; gap: 6px; text-align: center; padding: 56px 16px; }
  .empty b { margin-top: 8px; font-weight: 600; }
  .empty .muted { font-size: 13.5px; max-width: 360px; }
  .tablewrap { max-height: 360px; overflow: auto; transition: opacity var(--dur); }
  .tablewrap.dim { opacity: 0.55; }
  table { width: 100%; border-collapse: collapse; font-size: 14px; }
  th { text-align: left; font-weight: 500; color: var(--ink-2); padding: 8px 10px; position: sticky; top: 0; background: var(--surface); border-bottom: 1px solid var(--grid); }
  td { padding: 7px 10px; border-bottom: 1px solid var(--grid); }
  .num { text-align: right; font-variant-numeric: tabular-nums; }
  .note { font-size: 12.5px; margin: 8px 0 0; }
  .tops { display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 14px; }
  .error { margin: 0; }
</style>
