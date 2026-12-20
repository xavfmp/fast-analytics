<script lang="ts">
  import WorldMap from './WorldMap.svelte';
  import BreakdownTable from './BreakdownTable.svelte';
  import type { Source } from '../lib/api';
  import type { Filters } from '../lib/filters';
  import type { PeriodKey } from '../lib/types';

  let { source, period, filters, onfilter, groups, map = false }: {
    source: Source; period: PeriodKey; filters: Filters; onfilter: (dim: string, value: string) => void;
    groups: { dim: string; title: string; tabs?: { dim: string; title: string }[]; hint?: string }[]; map?: boolean;
  } = $props();
</script>

{#if map}<WorldMap {source} {period} {filters} {onfilter} />{/if}
<div class="grid">
  {#each groups as g (g.dim)}
    <BreakdownTable {source} dim={g.dim} title={g.title} {period} {filters} {onfilter} limit={10} tabs={g.tabs} hint={g.hint} />
  {/each}
</div>

<style>
  .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 340px), 1fr)); gap: 14px; align-items: stretch; }
</style>
