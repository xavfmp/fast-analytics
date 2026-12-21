<script lang="ts">
  import { onMount } from 'svelte';
  import ValueIcon from '../components/ValueIcon.svelte';
  import Skeleton from '../components/Skeleton.svelte';
  import Inbox from '@lucide/svelte/icons/inbox';
  import { countUp } from '../lib/countup';
  import { ApiError, get, statsUrl, type Source } from '../lib/api';
  import { formatNumber } from '../lib/format';
  import { intlTag, t, tr } from '../lib/i18n';
  import { valueLabel } from '../lib/labels';
  import LiveMap from '../components/LiveMap.svelte';
  import { fresh, livePoints, nextDelay, type LiveRes } from '../lib/live';

  let { source, tz }: { source: Source; tz: string } = $props();

  let data = $state<LiveRes | null>(null);
  let marks = $state<boolean[]>([]);
  let points = $state<ReturnType<typeof livePoints>>([]);
  let error = $state('');
  let timer: ReturnType<typeof setTimeout> | undefined;
  let alive = true;
  let seq = 0;

  async function tick() {
    clearTimeout(timer);
    if (!alive) return;
    const mine = ++seq;
    let ok = true;
    try {
      const res = await get<LiveRes>(statsUrl(source, 'live'));
      if (mine === seq) {
        marks = fresh(data ? data.recent : null, res.recent);
        const prev = data ? data.recent.reduce((m, r) => Math.max(m, Date.parse(r.t)), -Infinity) : undefined;
        points = livePoints(res.recent, prev);
        data = res;
        error = '';
      }
    } catch (e) {
      ok = false;
      if (mine === seq) error = e instanceof ApiError ? e.message : tr('Connexion perdue, nouvelle tentative…');
    }
    schedule(ok);
  }

  function schedule(ok: boolean) {
    clearTimeout(timer);
    const d = nextDelay({ ok, hidden: typeof document !== 'undefined' && document.hidden });
    if (d !== null && alive) timer = setTimeout(tick, d);
  }

  onMount(() => {
    tick();
    const vis = () => { if (!document.hidden) tick(); };
    document.addEventListener('visibilitychange', vis);
    return () => {
      alive = false;
      clearTimeout(timer);
      document.removeEventListener('visibilitychange', vis);
    };
  });

  const bars = $derived.by(() => {
    const pts = data?.per_minute ?? [];
    const max = Math.max(1, ...pts.map((p) => p.views));
    return pts.map((p) => ({ p, pct: p.views ? Math.max(4, (p.views / max) * 100) : 0 }));
  });
  let showAll = $state(false);
  const FEED = 12;
  const feed = $derived((data?.recent ?? []).slice(0, showAll ? 30 : FEED));
  const maxPage = $derived(Math.max(1, ...(data?.top_pages ?? []).map((r) => r.visitors)));
  const maxCountry = $derived(Math.max(1, ...(data?.top_countries ?? []).map((r) => r.visitors)));
  const clock = (iso: string, secs = true) =>
    new Date(iso).toLocaleTimeString(intlTag(), { timeZone: tz, hour: '2-digit', minute: '2-digit', ...(secs ? { second: '2-digit' } : {}) });
  const place = (h: { city: string; country: string }) =>
    [h.city, h.country ? valueLabel('country', h.country) : ''].filter(Boolean).join(', ') || tr('Inconnu');
  const hover = $state<{ i: number | null }>({ i: null });
</script>

<div class="live">
  {#if error}<p class="error" role="alert">{error}</p>{/if}

  <div class="band">
    <section class="card now" aria-live="polite">
      <span class="lbl"><span class="dot" class:on={(data?.online ?? 0) > 0}></span>{$t('En ligne')}</span>
      {#if data}<span class="n num" use:countUp={{ value: data.online, format: formatNumber, duration: 400 }}>{formatNumber(data.online)}</span>{:else}<span class="n"><Skeleton w="72px" h="60px" r="10px" /></span>{/if}
      <span class="muted sub">{$t('visiteurs, 5 dernières minutes')}</span>
    </section>

    <section class="card chart">
      <div class="cap"><h2>{$t('Pages vues par minute')}</h2><span class="muted hint" aria-live="polite">
        {#if hover.i !== null && bars[hover.i]}{clock(bars[hover.i].p.t, false)} · <b>{formatNumber(bars[hover.i].p.views)}</b> {$t('pages vues')}{:else}{$t('30 dernières minutes')}{/if}
      </span></div>
      <div class="bars" role="img" aria-label={$t('Pages vues par minute sur les 30 dernières minutes')} onpointerleave={() => (hover.i = null)}>
        {#each bars as b, i (b.p.t)}
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <div class="col" class:dimmed={hover.i !== null && hover.i !== i} onpointerenter={() => (hover.i = i)}>
            <span class="b" class:zero={b.pct === 0} style:height="{b.pct || 2}%"></span>
          </div>
        {/each}
      </div>
      <div class="axis muted"><span>{bars.length ? clock(bars[0].p.t, false) : ''}</span><span>{bars.length ? clock(bars[bars.length - 1].p.t, false) : ''}</span></div>
    </section>
  </div>

  <div class="mid">
    <LiveMap {points} loaded={data !== null} />
    <div class="tops">
    <section class="card box">
      <h2>{$t('Pages en ce moment')}</h2>
      {#each data?.top_pages ?? [] as r (r.value)}
        <div class="line"><span class="fill" style:width="{(r.visitors / maxPage) * 100}%"></span><span class="v" title={r.value}>{r.value}</span><span class="num">{formatNumber(r.visitors)}</span></div>
      {:else}<p class="muted empty">{data ? $t("Rien pour l'instant.") : '…'}</p>{/each}
    </section>
    <section class="card box">
      <h2>{$t('Pays en ce moment')}</h2>
      {#each data?.top_countries ?? [] as r (r.value)}
        <div class="line"><span class="fill" style:width="{(r.visitors / maxCountry) * 100}%"></span><ValueIcon dim="country" value={r.value} size={18} /><span class="v">{valueLabel('country', r.value)}</span><span class="num">{formatNumber(r.visitors)}</span></div>
      {:else}<p class="muted empty">{data ? $t("Rien pour l'instant.") : '…'}</p>{/each}
    </section>
  </div>
  </div>

  <section class="card box feed">
    <div class="feedhead"><h2>{$t('Dernières visites')}</h2>{#if data && data.recent.length}<span class="muted hint">{$t('{n} sur les 30 dernières minutes', { n: data.recent.length })}</span>{/if}</div>
    {#if data && !data.recent.length}
      <div class="empty0"><Inbox size={22} /><span class="muted">{$t('Aucune visite sur les 30 dernières minutes.')}</span></div>
    {:else if data}
      <ul>
        {#each feed as h, i (h.t + h.path + h.city + i)}
          <li class:new={marks[i]}>
            <span class="time">{clock(h.t)}</span>
            <ValueIcon dim="country" value={h.country} size={22} />
            <span class="what">
              <span class="path" title={h.path}>{h.path}</span>
              <span class="muted meta">{place(h)} · {h.device_type ? valueLabel('device_type', h.device_type) : '—'}{h.browser ? ' · ' + h.browser : ''}{h.referrer ? ' · ' + $t('depuis {site}', { site: h.referrer }) : ''}</span>
            </span>
          </li>
        {/each}
      </ul>
      {#if data.recent.length > FEED}
        <button class="more" onclick={() => (showAll = !showAll)}>{showAll ? $t('Voir moins') : $t('Voir les {n} autres', { n: data.recent.length - FEED })}</button>
      {/if}
    {:else}
      <div class="sk">{#each [0, 1, 2, 3] as k (k)}<Skeleton w="100%" h="38px" r="8px" />{/each}</div>
    {/if}
  </section>
</div>

<style>
  .live { display: grid; gap: 14px; min-width: 0; }
  .error { margin: 0; }
  h2 { font-size: 14px; }
  .band { display: grid; grid-template-columns: 250px minmax(0, 1fr); gap: 14px; align-items: stretch; }
  @media (max-width: 720px) { .band { grid-template-columns: 1fr; } }
  .now { padding: 18px 20px; display: grid; align-content: center; justify-items: start; gap: 6px; }
  .lbl { display: inline-flex; align-items: center; gap: 8px; font-size: 13.5px; font-weight: 500; color: var(--ink-2); }
  .n { font-size: 64px; font-weight: 620; line-height: 1; letter-spacing: -0.045em; }
  .sub { font-size: 12.5px; }
  .dot { width: 8px; height: 8px; border-radius: 50%; background: var(--axis); }
  .dot.on { background: var(--up); box-shadow: 0 0 0 0 color-mix(in srgb, var(--up) 50%, transparent); animation: pulse 2s infinite; }
  @keyframes pulse { 70% { box-shadow: 0 0 0 8px transparent; } 100% { box-shadow: 0 0 0 0 transparent; } }
  @media (prefers-reduced-motion: reduce) { .dot.on { animation: none; } }
  .chart { padding: 14px 16px 10px; display: flex; flex-direction: column; min-width: 0; min-height: 190px; }
  .cap { display: flex; justify-content: space-between; align-items: baseline; gap: 12px; margin-bottom: 10px; }
  .hint { font-size: 12.5px; }
  .bars { flex: 1; display: flex; align-items: stretch; gap: 3px; min-height: 100px; }
  .col { flex: 1; display: flex; align-items: flex-end; cursor: default; border-radius: 4px; }
  .col:hover { background: var(--wash); }
  .b { display: block; width: 100%; background: var(--series-1); border-radius: 3px 3px 1px 1px; transition: height 360ms var(--ease), opacity var(--dur); }
  .b.zero { opacity: 0.22; }
  .dimmed .b { opacity: 0.4; }
  .axis { display: flex; justify-content: space-between; font-size: 11.5px; margin-top: 6px; font-variant-numeric: tabular-nums; }
  .mid { display: grid; grid-template-columns: minmax(0, 3fr) minmax(0, 2fr); gap: 14px; align-items: stretch; }
  @media (max-width: 900px) { .mid { grid-template-columns: 1fr; } }
  .tops { display: grid; gap: 14px; align-content: start; }
  .box { padding: 14px 8px 8px; min-width: 0; }
  .box h2 { padding: 0 10px 8px; }
  .line { position: relative; display: flex; align-items: center; gap: 9px; height: 34px; padding: 0 10px; border-radius: var(--r-sm); isolation: isolate; font-size: 14px; }
  .line .fill { position: absolute; left: 0; top: 3px; bottom: 3px; border-radius: 6px; background: var(--accent-soft); z-index: -1; transition: width 400ms var(--ease); }
  .v { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .num { font-variant-numeric: tabular-nums; font-weight: 550; }
  .empty { margin: 4px 10px 8px; font-size: 14px; }
  .empty0 { display: grid; justify-items: center; gap: 6px; padding: 28px 0; color: var(--ink-3); }
  .feed { padding: 14px 16px 10px; }
  .feedhead { display: flex; justify-content: space-between; align-items: baseline; margin-bottom: 6px; }
  ul { list-style: none; margin: 0; padding: 0; columns: 2; column-gap: 32px; }
  @media (max-width: 900px) { ul { columns: 1; } }
  li { break-inside: avoid; display: grid; grid-template-columns: 64px 22px 1fr; align-items: start; gap: 10px; padding: 9px 8px; border-bottom: 1px solid var(--grid); border-radius: var(--r-sm); }
  li.new { animation: fresh 2.5s ease-out; }
  @keyframes fresh { from { background: var(--accent-soft); transform: translateY(-4px); opacity: 0.3; } to { background: transparent; } }
  @media (prefers-reduced-motion: reduce) { li.new { animation: none; } }
  .time { color: var(--ink-2); font-variant-numeric: tabular-nums; font-size: 13px; padding-top: 1px; }
  .what { display: grid; min-width: 0; }
  .path { font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .meta { font-size: 12.5px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .more { margin: 6px 0 2px 4px; border: 0; background: none; color: var(--accent); cursor: pointer; padding: 5px 8px; border-radius: var(--r-sm); font-size: 13.5px; font-weight: 500; }
  .more:hover { background: var(--accent-soft); }
  .sk { display: grid; gap: 8px; padding: 6px 0; }
</style>
