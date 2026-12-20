<script lang="ts">
  import Monitor from '@lucide/svelte/icons/monitor';
  import Smartphone from '@lucide/svelte/icons/smartphone';
  import Tablet from '@lucide/svelte/icons/tablet';
  import Tv from '@lucide/svelte/icons/tv';
  import { monogram } from '../lib/avatar';
  import { flagEmoji } from '../lib/flags';

  let { dim, value, size = 20 }: { dim: string; value: string; size?: number } = $props();

  const flag = $derived(dim === 'country' ? flagEmoji(value) : '');
  const m = $derived(monogram(value));
  const device = $derived(dim === 'device_type' ? ({ desktop: Monitor, mobile: Smartphone, tablet: Tablet, tv: Tv } as Record<string, typeof Monitor>)[value] ?? Monitor : null);
</script>

{#if dim !== 'path'}
  <span class="vi" style:width="{size}px" style:height="{size}px" style:--h={m.hue} style:font-size="{Math.round(size * 0.55)}px" aria-hidden="true">
    {#if value === '' || value === '0'}
      <i class="none"></i>
    {:else if flag}
      <span class="flag">{flag}</span>
    {:else if device}
      {@const Icon = device}<Icon size={Math.round(size * 0.78)} />
    {:else}
      <span class="mono">{m.letter}</span>
    {/if}
  </span>
{/if}

<style>
  .vi { display: inline-grid; place-items: center; flex: none; border-radius: 6px; color: var(--ink-2); }
  .flag { font-size: 1.5em; line-height: 1; font-family: 'Apple Color Emoji', 'Segoe UI Emoji', 'Noto Color Emoji', sans-serif; }
  .mono { width: 100%; height: 100%; display: grid; place-items: center; border-radius: 6px; font-weight: 650; color: hsl(var(--h) 55% 34%); background: hsl(var(--h) 70% 89%); }
  :global([data-theme='dark']) .mono { color: hsl(var(--h) 80% 82%); background: hsl(var(--h) 38% 24%); }
  @media (prefers-color-scheme: dark) { :global(:root:not([data-theme='light'])) .mono { color: hsl(var(--h) 80% 82%); background: hsl(var(--h) 38% 24%); } }
  .none { width: 6px; height: 6px; border-radius: 50%; background: var(--axis); }
</style>
