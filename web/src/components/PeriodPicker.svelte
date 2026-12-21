<script lang="ts">
  import { t } from '../lib/i18n';
  import type { PeriodKey } from '../lib/types';

  let { periods, value, onchange }: { periods: { key: PeriodKey; label: string }[]; value: PeriodKey; onchange: (k: PeriodKey) => void } = $props();

  let root = $state<HTMLElement>();
  let pill = $state({ x: 0, w: 0, ready: false });
  function measure() {
    const el = root?.querySelector<HTMLElement>('button[aria-pressed="true"]');
    if (el) pill = { x: el.offsetLeft, w: el.offsetWidth, ready: true };
  }
  $effect(() => { void value; queueMicrotask(measure); });
  $effect(() => {
    if (!root) return;
    const ro = new ResizeObserver(measure);
    ro.observe(root);
    document.fonts?.ready.then(measure);
    return () => ro.disconnect();
  });
</script>

<div class="seg" role="group" aria-label={$t('Période')} bind:this={root}>
  <span class="pill" class:ready={pill.ready} style:transform="translateX({pill.x}px)" style:width="{pill.w}px"></span>
  {#each periods as p (p.key)}
    <button type="button" aria-pressed={value === p.key} onclick={() => onchange(p.key)}>{$t(p.label)}</button>
  {/each}
</div>

<style>
  .seg { position: relative; display: inline-flex; gap: 0; padding: 3px; border-radius: 10px; border: 1px solid var(--border); background: var(--surface-2); max-width: 100%; overflow-x: auto; scrollbar-width: none; }
  .pill { position: absolute; top: 3px; bottom: 3px; left: 3px; border-radius: 7px; background: var(--surface); box-shadow: var(--shadow-sm), 0 0 0 1px var(--border); opacity: 0; }
  .pill.ready { opacity: 1; transition: transform 240ms var(--ease), width 240ms var(--ease); }
  button { position: relative; border: 0; background: transparent; padding: 5px 12px; border-radius: 7px; cursor: pointer; color: var(--ink-2); font-weight: 500; font-size: 13.5px; white-space: nowrap; transition: color var(--dur); }
  button:hover { color: var(--ink); }
  button[aria-pressed='true'] { color: var(--ink); }
</style>
