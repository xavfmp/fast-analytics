<script lang="ts">
  import Funnel from '@lucide/svelte/icons/funnel';
  import X from '@lucide/svelte/icons/x';
  import { flip } from 'svelte/animate';
  import { scale, slide } from 'svelte/transition';
  import { prefersReducedMotion } from '../lib/motion';
  import { DIM_LABELS, withoutFilter, type Filters } from '../lib/filters';
  import { t } from '../lib/i18n';
  import { valueLabel } from '../lib/labels';

  let { filters, onchange }: { filters: Filters; onchange: (f: Filters) => void } = $props();
  const dur = () => (prefersReducedMotion() ? 0 : 160);
  const entries = $derived(Object.entries(filters));
</script>

{#if entries.length}
  <div class="bar" role="group" aria-label={$t('Filtres actifs')} transition:slide={{ duration: dur() }}>
    <Funnel size={14} class="ico" />
    {#each entries as [k, v] (k)}
      <span class="chip" animate:flip={{ duration: dur() }} in:scale={{ start: 0.92, duration: dur() }}>
        <span class="muted">{$t(DIM_LABELS[k] ?? k)}</span>
        <b>{valueLabel(k, v)}</b>
        <button aria-label={$t('Retirer le filtre {name}', { name: $t(DIM_LABELS[k] ?? k) })} onclick={() => onchange(withoutFilter(filters, k))}><X size={12} /></button>
      </span>
    {/each}
    {#if entries.length > 1}<button class="clear" onclick={() => onchange({})}>{$t('Tout effacer')}</button>{/if}
  </div>
{/if}

<style>
  .bar { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; }
  .bar :global(.ico) { color: var(--ink-3); }
  .chip { display: inline-flex; align-items: center; gap: 6px; padding: 3px 4px 3px 11px; border-radius: 999px; border: 1px solid var(--border-strong); background: var(--surface); font-size: 13px; max-width: 100%; box-shadow: var(--shadow-sm); }
  .chip b { font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; max-width: 260px; }
  .chip button { border: 0; background: var(--wash); width: 20px; height: 20px; border-radius: 50%; cursor: pointer; display: grid; place-items: center; color: var(--ink-2); transition: background var(--dur), color var(--dur); }
  .chip button:hover { background: var(--down-soft); color: var(--down); }
  .clear { border: 0; background: none; color: var(--ink-2); cursor: pointer; padding: 4px 8px; border-radius: var(--r-sm); font-size: 13px; }
  .clear:hover { background: var(--wash); color: var(--ink); }
</style>
