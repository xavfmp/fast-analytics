<script lang="ts">
  import TrendingDown from '@lucide/svelte/icons/trending-down';
  import TrendingUp from '@lucide/svelte/icons/trending-up';
  import Minus from '@lucide/svelte/icons/minus';
  import Skeleton from './Skeleton.svelte';
  import { countUp } from '../lib/countup';
  import { formatDelta, formatNumber, previousCaption } from '../lib/format';
  import { t } from '../lib/i18n';
  import { sparkPath } from '../lib/spark';

  let { label, value, prev, loading = false, refreshing = false, series = [], color = 'var(--series-1)' }: {
    label: string; value: number; prev: number; loading?: boolean; refreshing?: boolean; series?: number[]; color?: string;
  } = $props();

  const d = $derived(formatDelta(value, prev));
  const text = $derived(d.pct === null ? (d.sign === 'up' ? $t('Nouveau') : '—') : `${d.pct > 0 ? '+' : d.pct < 0 ? '−' : ''}${Math.abs(d.pct)}${$t('\u00a0%')}`);
  const spark = $derived(sparkPath(series, 132, 44, 3));
  const gid = `kg-${Math.random().toString(36).slice(2, 8)}`;
</script>

<div class="kpi card" class:refreshing>
  <div class="label">{label}</div>
  {#if loading}
    <div class="sk"><Skeleton w="120px" h="38px" r="8px" /><Skeleton w="90px" h="20px" r="10px" /></div>
  {:else}
    <div class="value num" use:countUp={{ value, format: formatNumber }}>{formatNumber(value)}</div>
    <div class="delta {d.sign}" title={$t('Par rapport à la période précédente de même durée ({n})', { n: formatNumber(prev) })}>
      <span class="badge {d.sign === 'flat' ? '' : d.sign}">
        {#if d.sign === 'up'}<TrendingUp size={13} />{:else if d.sign === 'down'}<TrendingDown size={13} />{:else}<Minus size={13} />{/if}
        {text}
      </span>
      <span class="vs">{previousCaption(prev)}</span>
    </div>
  {/if}
  {#if spark.line && !loading}
    <svg class="spark" viewBox="0 0 132 44" width="132" height="44" aria-hidden="true">
      <defs>
        <linearGradient id={gid} x1="0" x2="0" y1="0" y2="1">
          <stop offset="0" stop-color={color} stop-opacity="0.22" /><stop offset="1" stop-color={color} stop-opacity="0" />
        </linearGradient>
      </defs>
      <path d={spark.area} fill="url(#{gid})" />
      <path d={spark.line} fill="none" stroke={color} stroke-width="1.6" stroke-linejoin="round" stroke-linecap="round" />
    </svg>
  {/if}
</div>

<style>
  .kpi { position: relative; padding: 16px 18px 16px; min-height: 124px; transition: opacity var(--dur); overflow: hidden; }
  .kpi.refreshing { opacity: 0.7; }
  .label { color: var(--ink-2); font-size: 13px; font-weight: 500; }
  .value { font-size: 36px; font-weight: 620; line-height: 1.1; margin: 6px 0 10px; letter-spacing: -0.03em; }
  .sk { display: grid; gap: 12px; margin-top: 10px; }
  .delta { display: flex; gap: 8px; align-items: center; font-size: 12.5px; flex-wrap: wrap; }
  .vs { color: var(--ink-3); }
  .spark { position: absolute; right: 12px; bottom: 12px; opacity: 0.95; }
  @media (max-width: 420px) { .spark { display: none; } }
</style>
