<script lang="ts">
  import { formatBucket, formatNumber, niceTicks, tickStep, type Interval } from '../lib/format';
  import { t } from '../lib/i18n';
  import type { Pt } from '../lib/types';

  let { points, interval, tz, dim = false }: { points: Pt[]; interval: Interval; tz: string; dim?: boolean } = $props();

  const H = 300;
  const M = { t: 14, r: 16, b: 30, l: 48 };
  const gid = `cg-${Math.random().toString(36).slice(2, 8)}`;
  let W = $state(720);
  let hover = $state<number | null>(null);

  const n = $derived(points.length);
  const ticks = $derived(niceTicks(Math.max(1, ...points.map((p) => Math.max(p.visitors, p.views))), 4));
  const top = $derived(ticks[ticks.length - 1]);
  const innerW = $derived(Math.max(1, W - M.l - M.r));
  const x = (i: number) => (n <= 1 ? M.l + innerW / 2 : M.l + (i * innerW) / (n - 1));
  const y = (v: number) => M.t + (H - M.t - M.b) * (1 - v / top);

  const line = (pick: (p: Pt) => number) => points.map((p, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)},${y(pick(p)).toFixed(1)}`).join('');
  const visitorsLine = $derived(line((p) => p.visitors));
  const viewsLine = $derived(line((p) => p.views));
  const area = $derived(n > 1 ? `${visitorsLine}L${x(n - 1).toFixed(1)},${y(0)}L${x(0).toFixed(1)},${y(0)}Z` : '');
  // changes whenever the dataset changes, so the lines are drawn again
  const drawKey = $derived(`${n}:${points[0]?.t.getTime() ?? 0}:${points[n - 1]?.t.getTime() ?? 0}:${interval}`);

  const xTicks = $derived.by(() => {
    const target = Math.max(2, Math.floor(innerW / 96));
    const step = tickStep(n, target, interval);
    const out: number[] = [];
    for (let i = 0; i < n; i += step) out.push(i);
    return out;
  });

  function pick(clientX: number, el: Element) {
    const px = clientX - el.getBoundingClientRect().left;
    if (n <= 1) return 0;
    return Math.min(n - 1, Math.max(0, Math.round(((px - M.l) / innerW) * (n - 1))));
  }
  function onkeydown(e: KeyboardEvent) {
    if (n === 0) return;
    if (e.key === 'ArrowRight') hover = hover === null ? 0 : Math.min(n - 1, hover + 1);
    else if (e.key === 'ArrowLeft') hover = hover === null ? n - 1 : Math.max(0, hover - 1);
    else if (e.key === 'Escape') hover = null;
    else return;
    e.preventDefault();
  }

  const hp = $derived(hover !== null ? points[hover] : null);
  const hprev = $derived(hover !== null && hover > 0 ? points[hover - 1] : null);
  const flip = $derived(hover !== null && x(hover) > W * 0.6);
  const delta = (cur: number, prev: number | undefined) => (prev === undefined ? '' : cur === prev ? '=' : `${cur > prev ? '+' : '−'}${formatNumber(Math.abs(cur - prev))}`);
</script>

<div class="chart" class:dim bind:clientWidth={W}>
  <div class="legend" aria-hidden="true">
    <span><i class="key" style="background: var(--series-1)"></i>{$t('Visiteurs')}</span>
    <span><i class="key" style="background: var(--series-2)"></i>{$t('Pages vues')}</span>
  </div>
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <svg
    width={W}
    height={H}
    role="img"
    aria-label={$t('Visiteurs et pages vues dans le temps. Flèches gauche/droite pour parcourir les valeurs.')}
    tabindex="0"
    onpointermove={(e) => (hover = pick(e.clientX, e.currentTarget))}
    onpointerleave={() => (hover = null)}
    onblur={() => (hover = null)}
    {onkeydown}
  >
    <defs>
      <linearGradient id={gid} x1="0" x2="0" y1="0" y2="1">
        <stop offset="0" stop-color="var(--series-1)" stop-opacity="0.22" />
        <stop offset="1" stop-color="var(--series-1)" stop-opacity="0" />
      </linearGradient>
    </defs>
    {#each ticks as tv (tv)}
      <line x1={M.l} x2={W - M.r} y1={y(tv)} y2={y(tv)} stroke={tv === 0 ? 'var(--axis)' : 'var(--grid)'} stroke-width="1" stroke-dasharray={tv === 0 ? undefined : '2 4'} />
      <text x={M.l - 10} y={y(tv) + 4} text-anchor="end" class="tick">{formatNumber(tv)}</text>
    {/each}
    {#each xTicks as i (i)}
      <text x={x(i)} y={H - 8} text-anchor="middle" class="tick">{formatBucket(points[i].t, interval, tz)}</text>
    {/each}

    {#key drawKey}
      {#if n > 1}
        <path d={area} fill="url(#{gid})" class="area" />
        <path d={viewsLine} pathLength="1" class="ln views" fill="none" stroke="var(--series-2)" stroke-width="1.75" stroke-linejoin="round" stroke-linecap="round" />
        <path d={visitorsLine} pathLength="1" class="ln" fill="none" stroke="var(--series-1)" stroke-width="2.25" stroke-linejoin="round" stroke-linecap="round" />
      {:else if n === 1}
        <circle cx={x(0)} cy={y(points[0].views)} r="4" fill="var(--series-2)" stroke="var(--surface)" stroke-width="2" />
        <circle cx={x(0)} cy={y(points[0].visitors)} r="4" fill="var(--series-1)" stroke="var(--surface)" stroke-width="2" />
      {/if}
    {/key}

    {#if hover !== null && hp}
      <line x1={x(hover)} x2={x(hover)} y1={M.t} y2={H - M.b} stroke="var(--border-strong)" stroke-width="1" />
      <circle cx={x(hover)} cy={y(hp.views)} r="7" fill="var(--series-2)" fill-opacity="0.18" />
      <circle cx={x(hover)} cy={y(hp.visitors)} r="7" fill="var(--series-1)" fill-opacity="0.2" />
      <circle cx={x(hover)} cy={y(hp.views)} r="3.5" fill="var(--series-2)" stroke="var(--surface)" stroke-width="2" />
      <circle cx={x(hover)} cy={y(hp.visitors)} r="3.5" fill="var(--series-1)" stroke="var(--surface)" stroke-width="2" />
    {/if}
  </svg>

  {#if hover !== null && hp}
    <div class="tip card" class:flip style="left: {x(hover)}px" role="status">
      <div class="when">{formatBucket(hp.t, interval, tz, true)}</div>
      <div class="row"><i class="key" style="background: var(--series-1)"></i><span class="lbl">{$t('Visiteurs')}</span><b>{formatNumber(hp.visitors)}</b><em>{delta(hp.visitors, hprev?.visitors)}</em></div>
      <div class="row"><i class="key" style="background: var(--series-2)"></i><span class="lbl">{$t('Pages vues')}</span><b>{formatNumber(hp.views)}</b><em>{delta(hp.views, hprev?.views)}</em></div>
    </div>
  {/if}
</div>

<style>
  .chart { position: relative; width: 100%; min-width: 0; overflow: hidden; transition: opacity var(--dur); }
  .chart.dim { opacity: 0.6; }
  svg { display: block; width: 100%; touch-action: pan-y; }
  svg:focus-visible { outline-offset: -2px; }
  .tick { fill: var(--ink-3); font-size: 11.5px; font-variant-numeric: tabular-nums; }
  .legend { display: flex; gap: 18px; font-size: 12.5px; color: var(--ink-2); padding: 0 0 6px 48px; flex-wrap: wrap; }
  .legend span { display: inline-flex; align-items: center; gap: 7px; }
  .key { display: inline-block; width: 10px; height: 10px; border-radius: 3px; }
  .ln { stroke-dasharray: 1; stroke-dashoffset: 0; animation: draw 700ms var(--ease) both; }
  .ln.views { animation-delay: 80ms; }
  .area { animation: fadein 700ms var(--ease) both; }
  @keyframes draw { from { stroke-dashoffset: 1; } to { stroke-dashoffset: 0; } }
  @keyframes fadein { from { opacity: 0; } }
  .tip { position: absolute; top: 30px; transform: translateX(14px); padding: 9px 12px; pointer-events: none; min-width: 190px; font-size: 13px; z-index: 2; box-shadow: var(--shadow-md); }
  .tip.flip { transform: translateX(calc(-100% - 14px)); }
  .when { color: var(--ink-2); margin-bottom: 6px; font-size: 12.5px; }
  .row { display: grid; grid-template-columns: 10px 1fr auto 44px; align-items: center; gap: 8px; line-height: 1.7; }
  .row b { font-size: 14px; font-variant-numeric: tabular-nums; }
  .row .lbl { color: var(--ink-2); }
  .row em { font-style: normal; font-size: 11.5px; color: var(--ink-3); text-align: right; font-variant-numeric: tabular-nums; }
</style>
