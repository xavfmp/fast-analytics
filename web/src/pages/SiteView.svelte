<script lang="ts">
  import FileText from '@lucide/svelte/icons/file-text';
  import Bot from '@lucide/svelte/icons/bot';
  import Globe from '@lucide/svelte/icons/globe';
  import LayoutDashboard from '@lucide/svelte/icons/layout-dashboard';
  import Link from '@lucide/svelte/icons/link';
  import Monitor from '@lucide/svelte/icons/monitor';
  import Radio from '@lucide/svelte/icons/radio';
  import Settings from '@lucide/svelte/icons/settings';
  import { fade } from 'svelte/transition';
  import Tabs from '../components/Tabs.svelte';
  import { monogram } from '../lib/avatar';
  import { prefersReducedMotion } from '../lib/motion';
  import BreakdownPage from '../components/BreakdownPage.svelte';
  import FilterBar from '../components/FilterBar.svelte';
  import OverviewPanel from '../components/OverviewPanel.svelte';
  import PeriodPicker from '../components/PeriodPicker.svelte';
  import BotsTab from '../components/BotsTab.svelte';
  import LiveTab from './LiveTab.svelte';
  import SiteSettings from './SiteSettings.svelte';
  import { get, siteUrl, statsUrl, type Source } from '../lib/api';
  import { parseFilters, withFilter, type Filters } from '../lib/filters';
  import { formatNumber } from '../lib/format';
  import { t, tk } from '../lib/i18n';
  import { TABS, hrefFor, type Tab } from '../lib/nav';
  import { availablePeriods } from '../lib/period';
  import { period, route } from '../lib/store';

  let { source, tab }: { source: Source; tab: Tab } = $props();

  let site = $state<{ domain: string; timezone: string } | null>(null);
  let online = $state<number | null>(null);
  let retention = $state(12);
  const periods = $derived(availablePeriods(retention));
  $effect(() => {
    get<{ retention_months: number }>('/api/config').then((c) => { retention = c.retention_months; }).catch(() => {});
  });
  // A remembered multi-year choice falls back to 12 months if the retention shrank.
  $effect(() => { if (!periods.some((p) => p.key === $period)) period.set('12m'); });

  const filters = $derived(parseFilters($route.query.get('filters') ?? ''));
  const ICONS = { overview: LayoutDashboard, live: Radio, pages: FileText, sources: Link, locations: Globe, devices: Monitor, bots: Bot, settings: Settings };
  const tabItems = $derived(
    TABS.filter((t) => t.key !== 'settings' || source.kind === 'site').map((t) => ({
      key: t.key, label: t.label, icon: ICONS[t.key],
      href: hrefFor(source, t.key, t.key === 'settings' || t.key === 'live' || t.key === 'bots' ? {} : filters),
    })),
  );
  const mono = $derived(monogram(site?.domain ?? ''));
  const dur = () => (prefersReducedMotion() ? 0 : 140);

  function go(tabKey: Tab, f: Filters) {
    location.hash = hrefFor(source, tabKey, f);
  }
  const onfilter = (dim: string, value: string) => go(tab, withFilter(filters, dim, value));

  $effect(() => {
    const s = source;
    site = null;
    get<{ domain: string; timezone: string }>(siteUrl(s)).then((v) => (site = v)).catch(() => {});
  });

  $effect(() => {
    const s = source;
    let alive = true;
    const poll = async () => {
      try {
        const r = await get<{ visitors: number }>(statsUrl(s, 'realtime'));
        if (alive) online = r.visitors;
      } catch { /* keep the last value */ }
    };
    poll();
    const id = setInterval(poll, 15000);
    return () => { alive = false; clearInterval(id); };
  });
</script>

<main class="page">
  <header class="head">
    <div class="id">
      <span class="av" style:--h={mono.hue} aria-hidden="true">{site ? mono.letter : ''}</span>
      <div class="ttl">
        <h1>{site?.domain ?? '\u00a0'}</h1>
        <p class="online muted" aria-live="polite" hidden={tab === 'live'}>
          <span class="dot" class:on={(online ?? 0) > 0}></span>
          {online === null ? '…' : $t('{n} en ligne', { n: formatNumber(online) })}
        </p>
      </div>
    </div>
    {#if tab !== 'settings' && tab !== 'live'}<PeriodPicker {periods} value={$period} onchange={(k) => period.set(k)} />{/if}
  </header>

  <Tabs items={tabItems} active={tab} />

  {#if tab !== 'settings' && tab !== 'live' && tab !== 'bots'}<FilterBar {filters} onchange={(f) => go(tab, f)} />{/if}

  {#key tab}
  <div class="pane" in:fade={{ duration: dur() }}>
  {#if tab === 'overview'}
    <OverviewPanel {source} period={$period} {filters} {onfilter} siteTz={site?.timezone ?? 'UTC'} />
  {:else if tab === 'live'}
    <LiveTab {source} tz={site?.timezone ?? 'UTC'} />
  {:else if tab === 'pages'}
    <BreakdownPage {source} period={$period} {filters} {onfilter} groups={[{ dim: 'path', title: tk('Pages') }]} />
  {:else if tab === 'sources'}
    <BreakdownPage {source} period={$period} {filters} {onfilter} groups={[
      { dim: 'referrer', title: tk('Sources') },
      { dim: 'utm_source', title: tk('Campagnes (UTM)'), tabs: [{ dim: 'utm_source', title: tk('Source') }, { dim: 'utm_medium', title: tk('Medium') }, { dim: 'utm_campaign', title: tk('Campagne') }],
        hint: tk('Aucune campagne détectée. Ajoutez ?utm_source=…&utm_medium=…&utm_campaign=… aux liens que vous partagez pour les suivre ici.') }]} />
  {:else if tab === 'locations'}
    <BreakdownPage {source} period={$period} {filters} {onfilter} map groups={[
      { dim: 'country', title: tk('Pays') }, { dim: 'region', title: tk('Région') },
      { dim: 'city', title: tk('Ville') }, { dim: 'asn', title: tk('FAI') }]} />
  {:else if tab === 'devices'}
    <BreakdownPage {source} period={$period} {filters} {onfilter} groups={[
      { dim: 'browser', title: tk('Navigateur') }, { dim: 'os', title: tk('Système') }, { dim: 'device_type', title: tk('Appareil') }]} />
  {:else if tab === 'bots'}
    <BotsTab {source} period={$period} />
  {:else if tab === 'settings' && source.kind === 'site'}
    <SiteSettings id={source.id} onchange={(s) => (site = { domain: s.domain, timezone: s.timezone })} />
  {/if}
  </div>
  {/key}
</main>

<style>
  .page { max-width: 1080px; margin: 0 auto; padding: 28px 20px 56px; display: grid; gap: 18px; }
  .page > :global(*) { min-width: 0; }
  .pane { display: grid; gap: 14px; min-width: 0; }
  .head { display: flex; justify-content: space-between; align-items: center; gap: 16px; flex-wrap: wrap; }
  .id { display: flex; align-items: center; gap: 12px; min-width: 0; }
  .av { width: 40px; height: 40px; border-radius: 11px; display: grid; place-items: center; font-weight: 650; font-size: 17px; flex: none; color: hsl(var(--h) 55% 32%); background: hsl(var(--h) 75% 89%); }
  :global([data-theme='dark']) .av { color: hsl(var(--h) 85% 82%); background: hsl(var(--h) 38% 23%); }
  .ttl { min-width: 0; }
  h1 { font-size: 22px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .online { margin: 1px 0 0; font-size: 13px; display: flex; align-items: center; gap: 7px; }
  .dot { width: 7px; height: 7px; border-radius: 50%; background: var(--axis); display: inline-block; }
  .dot.on { background: var(--up); box-shadow: 0 0 0 3px var(--up-soft); }
</style>
