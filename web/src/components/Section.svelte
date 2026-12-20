<script lang="ts">
  import type { Snippet } from 'svelte';
  let { title, desc = '', tone = '', children, actions }: { title: string; desc?: string; tone?: '' | 'danger'; children: Snippet; actions?: Snippet } = $props();
</script>

<section class="card sec" class:danger={tone === 'danger'}>
  <header>
    <div><h2>{title}</h2>{#if desc}<p class="muted">{desc}</p>{/if}</div>
    {#if actions}<div class="act">{@render actions()}</div>{/if}
  </header>
  <div class="body">{@render children()}</div>
</section>

<style>
  .sec { padding: 20px 22px; min-width: 0; }
  .body { min-width: 0; }
  @media (max-width: 480px) { .sec { padding: 16px; } }
  header { display: flex; justify-content: space-between; gap: 16px; align-items: flex-start; margin-bottom: 14px; flex-wrap: wrap; }
  h2 { font-size: 15px; }
  p { margin: 3px 0 0; font-size: 13.5px; max-width: 56ch; }
  .danger { border-color: color-mix(in srgb, var(--down) 35%, var(--border)); }
  .danger h2 { color: var(--down); }
</style>
