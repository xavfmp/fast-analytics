<script lang="ts">
  import type { Component } from 'svelte';
  import { t } from '../lib/i18n';

  interface Item { key: string; label: string; href: string; icon?: Component<{ size?: number }> }
  let { items, active }: { items: Item[]; active: string } = $props();

  let nav = $state<HTMLElement>();
  let ind = $state({ x: 0, w: 0, ready: false });

  function measure() {
    const el = nav?.querySelector<HTMLElement>('a[aria-current="page"]');
    if (!nav || !el) return void (ind.w = 0);
    ind = { x: el.offsetLeft, w: el.offsetWidth, ready: true };
  }
  $effect(() => {
    void active; void items.length;
    queueMicrotask(measure);
  });
  $effect(() => {
    if (!nav) return;
    const ro = new ResizeObserver(measure);
    ro.observe(nav);
    document.fonts?.ready.then(measure);
    return () => ro.disconnect();
  });
</script>

<nav class="tabs" aria-label={$t('Sections')} bind:this={nav}>
  {#each items as it (it.key)}
    <a href={it.href} aria-current={active === it.key ? 'page' : undefined}>
      {#if it.icon}<it.icon size={15} />{/if}{$t(it.label)}
    </a>
  {/each}
  <span class="ind" class:ready={ind.ready} style:transform="translateX({ind.x}px)" style:width="{ind.w}px"></span>
</nav>

<style>
  .tabs { position: relative; display: flex; gap: 2px; border-bottom: 1px solid var(--border); overflow-x: auto; scrollbar-width: none; }
  .tabs::-webkit-scrollbar { display: none; }
  a {
    display: inline-flex; align-items: center; gap: 7px; padding: 9px 12px 11px; color: var(--ink-2);
    white-space: nowrap; font-weight: 500; font-size: 14px; border-radius: var(--r-sm) var(--r-sm) 0 0;
    transition: color var(--dur), background var(--dur);
  }
  a:hover { color: var(--ink); text-decoration: none; background: var(--wash); }
  a[aria-current='page'] { color: var(--ink); }
  a :global(svg) { opacity: 0.75; }
  a[aria-current='page'] :global(svg) { opacity: 1; color: var(--accent); }
  .ind { position: absolute; left: 0; bottom: -1px; height: 2px; background: var(--accent); border-radius: 2px 2px 0 0; opacity: 0; }
  .ind.ready { opacity: 1; transition: transform 260ms var(--ease), width 260ms var(--ease); }
</style>
