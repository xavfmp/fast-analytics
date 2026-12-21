<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { createMap, esc, L } from '../lib/leafletBase';
  import { t, tr } from '../lib/i18n';
  import { valueLabel } from '../lib/labels';
  import type { LivePoint } from '../lib/live';

  let { points, loaded }: { points: LivePoint[]; loaded: boolean } = $props();

  let el = $state<HTMLDivElement>();
  let map: L.Map | undefined;
  let layer: L.LayerGroup | undefined;
  let ready = $state(false);
  let fitted = false;

  function draw(pts: LivePoint[]) {
    if (!map || !layer) return;
    layer.clearLayers();
    for (const p of pts) {
      const tip = `<b>${esc(p.city)}, ${esc(valueLabel('country', p.country))}</b><br>${tr('{n} visite récente|{n} visites récentes', { n: p.count })}`;
      L.circleMarker([p.lat, p.lon], { radius: 5 + Math.min(7, Math.sqrt(p.count) * 2), className: 'fa-live', weight: 2 }).bindTooltip(tip, { direction: 'top' }).addTo(layer);
      if (p.fresh) L.marker([p.lat, p.lon], { icon: L.divIcon({ className: '', html: '<div class="fa-ping"></div>', iconSize: [14, 14] }), interactive: false, keyboard: false }).addTo(layer);
    }
    // frame the points once; afterwards the view is the user's
    if (!fitted && pts.length) {
      fitted = true;
      map.fitBounds(L.latLngBounds(pts.map((p) => [p.lat, p.lon] as [number, number])), { padding: [40, 40], maxZoom: 6 });
    }
  }

  onMount(() => {
    const m = createMap(el!);
    layer = L.layerGroup().addTo(m);
    map = m;
    const ro = new ResizeObserver(() => m.invalidateSize());
    ro.observe(el!);
    ready = true;
    return () => { ro.disconnect(); m.remove(); map = undefined; };
  });

  $effect(() => {
    const pts = points;
    if (!ready) return;
    untrack(() => draw(pts));
  });
</script>

<section class="card box">
  <header><h2>{$t('Visites récentes')}</h2><span class="muted sub">{$t('30 dernières minutes')}</span></header>
  <div class="frame">
    <div class="leaf fa-map" bind:this={el}></div>
    {#if loaded && !points.length}
      <p class="none card muted">{$t("Aucune visite localisée pour l'instant.")}</p>
    {/if}
  </div>
</section>

<style>
  .box { padding: 14px 14px 12px; min-width: 0; display: flex; flex-direction: column; }
  header { display: flex; justify-content: space-between; align-items: baseline; gap: 10px; padding: 0 4px 8px; }
  h2 { font-size: 14px; }
  .sub { font-size: 12.5px; }
  .frame { position: relative; flex: 1; display: flex; }
  .leaf { flex: 1; min-height: 280px; }
  .none { position: absolute; left: 50%; top: 14px; transform: translateX(-50%); z-index: 500; padding: 8px 12px; font-size: 13px; width: max-content; max-width: calc(100% - 24px); text-align: center; box-shadow: var(--shadow-md); }
</style>
