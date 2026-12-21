<script lang="ts">
  import { untrack } from 'svelte';
  import Skeleton from './Skeleton.svelte';
  import { get, statsUrl } from '../lib/api';
  import { monogram } from '../lib/avatar';
  import { formatNumber } from '../lib/format';
  import { t } from '../lib/i18n';
  import { computeRange } from '../lib/period';
  import { sparkPath } from '../lib/spark';
  import type { Site, SummaryRes } from '../lib/types';

  let { site }: { site: Site } = $props();

  let sum = $state<SummaryRes | null>(null);
  let failed = $state(false);
  const m = $derived(monogram(site.domain));
  const series = $derived((sum?.series ?? []).map((p) => p.visitors));
  const spark = $derived(sparkPath(series, 220, 48, 3));
  const gid = `sc-${Math.random().toString(36).slice(2, 8)}`;

  $effect(() => {
    const id = site.id;
    untrack(() => {
      const r = computeRange('7d');
      get<SummaryRes>(statsUrl({ kind: 'site', id }, 'summary', { from: r.from.toISOString(), to: r.to.toISOString(), interval: 'day' }))
        .then((v) => (sum = v)).catch(() => (failed = true));
    });
  });
</script>

<a class="card site" href={`#/site/${site.id}`}>
  <div class="top">
    <span class="av" style:--h={m.hue} aria-hidden="true">{m.letter}</span>
    <div class="nm"><b title={site.domain}>{site.domain}</b><span class="muted tz">{site.timezone}</span></div>
  </div>
  <div class="body">
    {#if sum}
      <div class="kpi"><span class="v num">{formatNumber(sum.visitors)}</span><span class="muted">{$t('visiteurs · 7 jours')}</span></div>
      {#if spark.line}
        <svg viewBox="0 0 220 48" preserveAspectRatio="none" aria-hidden="true">
          <defs><linearGradient id={gid} x1="0" x2="0" y1="0" y2="1"><stop offset="0" stop-color="var(--accent)" stop-opacity="0.22" /><stop offset="1" stop-color="var(--accent)" stop-opacity="0" /></linearGradient></defs>
          <path d={spark.area} fill="url(#{gid})" /><path d={spark.line} fill="none" stroke="var(--accent)" stroke-width="1.6" vector-effect="non-scaling-stroke" stroke-linejoin="round" />
        </svg>
      {/if}
    {:else if failed}
      <span class="muted">{$t('Statistiques indisponibles')}</span>
    {:else}
      <Skeleton w="70px" h="28px" r="8px" /><Skeleton w="100%" h="40px" r="8px" />
    {/if}
  </div>
</a>

<style>
  .site { display: grid; gap: 14px; padding: 16px 18px 14px; color: var(--ink); transition: border-color var(--dur), box-shadow var(--dur), transform var(--dur) var(--ease); min-width: 0; }
  .site:hover { text-decoration: none; border-color: var(--border-strong); box-shadow: var(--shadow-md); transform: translateY(-1px); }
  .top { display: flex; align-items: center; gap: 11px; min-width: 0; }
  .av { width: 34px; height: 34px; border-radius: 10px; display: grid; place-items: center; font-weight: 650; flex: none; color: hsl(var(--h) 55% 32%); background: hsl(var(--h) 75% 89%); }
  :global([data-theme='dark']) .av { color: hsl(var(--h) 85% 82%); background: hsl(var(--h) 38% 23%); }
  .nm { display: grid; min-width: 0; }
  .nm b { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-weight: 600; }
  .tz { font-size: 12.5px; }
  .body { display: grid; gap: 8px; min-height: 84px; align-content: end; }
  .kpi { display: flex; align-items: baseline; gap: 8px; flex-wrap: wrap; }
  .v { font-size: 26px; font-weight: 620; letter-spacing: -0.03em; }
  .kpi .muted { font-size: 12.5px; }
  svg { width: 100%; height: 44px; display: block; }
</style>
