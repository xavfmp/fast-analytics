<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { createMap, esc, L } from '../lib/leafletBase';
  import { get, statsUrl, type Source } from '../lib/api';
  import { serializeFilters, type Filters } from '../lib/filters';
  import { HeatLayer } from 'leaflet.heat';
  import { clusterCities, heatPoints } from '../lib/cluster';
  import { formatNumber } from '../lib/format';
  import { t, tr } from '../lib/i18n';
  import { rampColor, RAMP, shades } from '../lib/choropleth';
  import { flagEmoji } from '../lib/flags';
  import { valueLabel } from '../lib/labels';
  import { computeRange } from '../lib/period';
  import type { City, PeriodKey, Row } from '../lib/types';

  let { source, period, filters, onfilter }: {
    source: Source; period: PeriodKey; filters: Filters; onfilter: (dim: string, value: string) => void;
  } = $props();

  let el = $state<HTMLDivElement>();
  let map: L.Map | undefined;
  let markers: L.LayerGroup | undefined;
  let ready = $state(false);
  let cities = $state<City[]>([]);
  let loading = $state(true);
  let mode = $state<'heat' | 'points' | 'countries'>('countries');
  let countries = $state<Row[]>([]);
  let borders = $state<Record<string, number[][][][]> | undefined>();
  let countryLayer: L.GeoJSON | undefined;
  let cseq = 0;
  let heat: L.Layer | undefined;
  let seq = 0;

  async function load(src: Source, p: PeriodKey, f: string) {
    const mine = ++seq;
    loading = true;
    try {
      const r = computeRange(p);
      const params: Record<string, string> = { from: r.from.toISOString(), to: r.to.toISOString(), limit: '500' };
      if (f) params.filters = f;
      const res = await get<City[]>(statsUrl(src, 'cities', params));
      if (mine === seq) cities = res;
    } catch {
      if (mine === seq) cities = [];
    } finally {
      if (mine === seq) loading = false;
    }
  }
  $effect(() => {
    const a = [source, period, serializeFilters(filters)] as const;
    untrack(() => load(a[0], a[1], a[2]));
  });

  // The country view needs the visitors per country and the country outlines; the outlines are a separate chunk, fetched on first use.
  async function loadCountries(src: Source, p: PeriodKey, f: string) {
    const mine = ++cseq;
    try {
      const r = computeRange(p);
      const params: Record<string, string> = { dim: 'country', from: r.from.toISOString(), to: r.to.toISOString(), limit: '500' };
      if (f) params.filters = f;
      const [rows, geo] = await Promise.all([get<Row[]>(statsUrl(src, 'breakdown', params)), borders ? Promise.resolve(borders) : import('../assets/countries.json').then((m) => m.default as unknown as Record<string, number[][][][]>)]);
      if (mine !== cseq) return;
      borders = geo;
      countries = rows;
    } catch {
      if (mine === cseq) countries = [];
    }
  }
  $effect(() => {
    if (mode !== 'countries') return;
    const a = [source, period, serializeFilters(filters)] as const;
    untrack(() => loadCountries(a[0], a[1], a[2]));
  });

  const label = (c: City) => `${c.city}, ${valueLabel('country', c.country)}`;

  const shaded = $derived(shades(countries));
  const topCountry = $derived(Math.max(0, ...countries.map((r) => r.visitors)));

  function drawCountries() {
    if (!map || !borders) return;
    const features = [...shaded].filter(([code]) => borders![code]).map(([code, v]) => ({
      type: 'Feature' as const, properties: { code, visitors: v.visitors, t: v.t }, geometry: { type: 'MultiPolygon' as const, coordinates: borders![code] },
    }));
    countryLayer = L.geoJSON({ type: 'FeatureCollection', features } as never, {
      style: (f) => ({ className: 'fa-co', fillColor: rampColor(f!.properties.t), fillOpacity: 0.85, color: rampColor(f!.properties.t), weight: 1, opacity: 1 }),
      onEachFeature: (f, layer) => {
        const code = f.properties.code as string;
        layer.bindTooltip(`<b>${flagEmoji(code)} ${esc(valueLabel('country', code))}</b><br>${tr('{n} visiteur|{n} visiteurs', { n: f.properties.visitors })}`, { sticky: true, direction: 'top' });
        layer.on('click', () => onfilter('country', code));
      },
    }).addTo(map);
  }

  function draw() {
    if (!map || !markers) return;
    markers.clearLayers();
    if (heat) { map.removeLayer(heat); heat = undefined; }
    if (countryLayer) { map.removeLayer(countryLayer); countryLayer = undefined; }
    if (mode === 'countries') { drawCountries(); return; }
    if (mode === 'heat') {
      heat = new HeatLayer(heatPoints(cities), { radius: 22, blur: 18, minOpacity: 0.45, max: 2, maxZoom: 2, gradient: { 0.2: '#5e6ad2', 0.5: '#a78bfa', 0.75: '#e8a04a', 1: '#fff1cf' } }) as unknown as L.Layer; // its typings extend a separate copy of Leaflet's types
      map.addLayer(heat);
      return;
    }
    const clusters = clusterCities(cities, map.getZoom(), 64);
    const max = Math.max(1, ...clusters.map((k) => k.visitors));
    for (const k of clusters) {
      const r = 5 + 9 * Math.sqrt(k.visitors / max);
      if (k.count === 1) {
        const c = k.cities[0];
        L.circleMarker([c.lat, c.lon], { radius: r, className: 'fa-pt', weight: 2 })
          .bindTooltip(`<b>${esc(label(c))}</b><br>${tr('{n} visiteur|{n} visiteurs', { n: c.visitors })}`, { direction: 'top' })
          .on('click', () => onfilter('city', c.city))
          .addTo(markers);
      } else {
        const d = Math.round(r * 2 + 10);
        const top = k.cities.slice(0, 5).map((c) => `${esc(c.city)} · ${formatNumber(c.visitors)}`).join('<br>');
        L.marker([k.lat, k.lon], {
          icon: L.divIcon({ className: 'fa-cl', html: `<span>${formatNumber(k.visitors)}</span>`, iconSize: [d, d] }),
        })
          .bindTooltip(`<b>${tr('{n} ville|{n} villes', { n: k.count })} · ${tr('{n} visiteur|{n} visiteurs', { n: k.visitors })}</b><br>${top}${k.count > 5 ? '<br>…' : ''}`, { direction: 'top' })
          .on('click', () => map!.fitBounds(L.latLngBounds(k.cities.map((c) => [c.lat, c.lon] as [number, number])), { padding: [60, 60], maxZoom: 14 }))
          .addTo(markers);
      }
    }
  }

  function fit() {
    if (!map) return;
    if (mode === 'countries') return void map.setView([25, 10], 2);
    if (!cities.length) return void map.setView([25, 10], 2);
    map.fitBounds(L.latLngBounds(cities.map((c) => [c.lat, c.lon] as [number, number])), { padding: [40, 40], maxZoom: 6 });
  }

  onMount(() => {
    const m = createMap(el!);
    markers = L.layerGroup().addTo(m);
    m.on('zoomend', draw);
    map = m;
    const ro = new ResizeObserver(() => m.invalidateSize());
    ro.observe(el!);
    ready = true;
    return () => { ro.disconnect(); m.remove(); map = undefined; };
  });

  $effect(() => {
    void cities; void mode; void shaded; void borders;
    if (!ready) return;
    untrack(() => { fit(); draw(); });
  });
</script>

<section class="card map" class:dim={loading && cities.length > 0}>
  <header>
    <h2>{$t('Carte')}</h2>
    <div class="seg" role="group" aria-label={$t('Affichage de la carte')}>
      <button type="button" class:on={mode === 'countries'} aria-pressed={mode === 'countries'} onclick={() => (mode = 'countries')}>{$t('Pays')}</button>
      <button type="button" class:on={mode === 'points'} aria-pressed={mode === 'points'} onclick={() => (mode = 'points')}>{$t('Points')}</button>
      <button type="button" class:on={mode === 'heat'} aria-pressed={mode === 'heat'} onclick={() => (mode = 'heat')}>{$t('Chaleur')}</button>
    </div>
  </header>
  <div class="frame">
    <div class="leaf fa-map" bind:this={el}></div>
    {#if mode === 'countries' && shaded.size}
      <div class="legend card" aria-hidden="true">
        <span>1</span>
        <i style="background: linear-gradient(90deg, {RAMP.join(', ')})"></i>
        <span>{formatNumber(topCountry)}</span>
      </div>
    {/if}
    {#if mode === 'countries' && !shaded.size && borders}
      <p class="none card muted">{$t('Aucun pays sur cette période.')}</p>
    {:else if mode !== 'countries' && !cities.length && !loading}
      <p class="none card muted">{$t('Aucune ville localisée sur cette période. Les coordonnées sont enregistrées pour les nouvelles visites.')}</p>
    {/if}
  </div>
</section>

<style>
  .map { padding: 14px 14px 12px; min-width: 0; transition: opacity var(--dur); }
  .map.dim { opacity: 0.75; }
  header { display: flex; justify-content: space-between; align-items: baseline; gap: 10px; flex-wrap: wrap; padding: 0 4px 8px; }
  h2 { font-size: 14px; }
  .seg { display: inline-flex; gap: 2px; padding: 2px; border-radius: var(--r-sm); background: var(--wash); }
  .seg button { border: 0; background: none; padding: 3px 10px; border-radius: 6px; font-size: 13px; font-weight: 500; color: var(--ink-2); cursor: pointer; transition: background var(--dur), color var(--dur); }
  .seg button:hover { color: var(--ink); }
  .seg button.on { background: var(--surface); color: var(--ink); box-shadow: var(--shadow-sm); }
  .frame { position: relative; }
  .leaf { height: 440px; }
  @media (max-width: 640px) { .leaf { height: 320px; } }
  .legend { position: absolute; left: 12px; bottom: 26px; z-index: 500; display: flex; align-items: center; gap: 8px; padding: 5px 10px; font-size: 12px; color: var(--ink-2); box-shadow: var(--shadow-md); }
  .legend i { width: 110px; height: 8px; border-radius: 4px; }
  .none { position: absolute; left: 50%; top: 14px; transform: translateX(-50%); z-index: 500; padding: 8px 12px; font-size: 13px; width: max-content; max-width: calc(100% - 24px); text-align: center; box-shadow: var(--shadow-md); }

</style>
