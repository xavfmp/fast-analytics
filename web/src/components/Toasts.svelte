<script lang="ts">
  import Check from '@lucide/svelte/icons/check';
  import X from '@lucide/svelte/icons/x';
  import { flip } from 'svelte/animate';
  import { fly } from 'svelte/transition';
  import { prefersReducedMotion } from '../lib/motion';
  import { t } from '../lib/i18n';
  import { dismissToast, toasts } from '../lib/toast';

  const dur = () => (prefersReducedMotion() ? 0 : 200);
</script>

<div class="stack" aria-live="polite" aria-atomic="false">
  {#each $toasts as toast (toast.id)}
    <div class="toast card {toast.kind}" role={toast.kind === 'error' ? 'alert' : 'status'} in:fly={{ y: 12, duration: dur() }} out:fly={{ x: 24, duration: dur() }} animate:flip={{ duration: dur() }}>
      <span class="ic">{#if toast.kind === 'ok'}<Check size={14} />{:else}!{/if}</span>
      <span class="msg">{toast.message}</span>
      <button class="x" aria-label={$t('Fermer')} onclick={() => dismissToast(toast.id)}><X size={14} /></button>
    </div>
  {/each}
</div>

<style>
  .stack { position: fixed; right: 16px; bottom: 16px; display: grid; gap: 8px; z-index: 50; width: min(360px, calc(100vw - 32px)); }
  .toast { display: flex; align-items: center; gap: 10px; padding: 10px 10px 10px 12px; box-shadow: var(--shadow-md); font-size: 14px; }
  .ic { width: 20px; height: 20px; border-radius: 50%; display: grid; place-items: center; flex: none; font-size: 12px; font-weight: 700; background: var(--up-soft); color: var(--up); }
  .error .ic { background: var(--down-soft); color: var(--down); }
  .msg { flex: 1; min-width: 0; overflow-wrap: anywhere; }
  .x { border: 0; background: none; cursor: pointer; color: var(--ink-3); padding: 4px; border-radius: 6px; display: grid; }
  .x:hover { background: var(--wash); color: var(--ink); }
</style>
