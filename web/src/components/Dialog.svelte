<script lang="ts">
  import X from '@lucide/svelte/icons/x';
  import type { Snippet } from 'svelte';
  import { t } from '../lib/i18n';

  let { open = $bindable(false), title, children }: { open: boolean; title: string; children: Snippet } = $props();
  let dlg = $state<HTMLDialogElement>();

  $effect(() => {
    if (!dlg) return;
    if (open && !dlg.open) dlg.showModal();
    else if (!open && dlg.open) dlg.close();
  });
</script>

<dialog bind:this={dlg} class="modal card" aria-label={title} onclose={() => (open = false)} onclick={(e) => { if (e.target === dlg) open = false; }}>
  {#if open}
    <button class="close btn ghost" aria-label={$t('Fermer')} onclick={() => (open = false)}><X size={16} /></button>
    <h2>{title}</h2>
    {@render children()}
  {/if}
</dialog>

<style>
  .modal { padding: 24px; width: min(440px, calc(100vw - 32px)); margin: auto; color: var(--ink); box-shadow: var(--shadow-md); }
  .modal[open] { animation: rise 200ms var(--ease); }
  .modal::backdrop { background: rgba(10, 10, 20, 0.5); backdrop-filter: blur(2px); animation: fade 200ms; }
  @keyframes rise { from { opacity: 0; transform: translateY(10px) scale(0.985); } }
  @keyframes fade { from { opacity: 0; } }
  .close { position: absolute; top: 10px; right: 10px; padding: 6px; }
  h2 { font-size: 18px; margin-bottom: 12px; padding-right: 28px; }
</style>
