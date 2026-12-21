<script lang="ts">
  import Dialog from './Dialog.svelte';
  import { t } from '../lib/i18n';

  let { open = $bindable(false), title, message, confirmLabel = '', danger = false, requireText = '', onconfirm }: {
    open: boolean; title: string; message: string; confirmLabel?: string; danger?: boolean; requireText?: string; onconfirm: () => void | Promise<void>;
  } = $props();
  let typed = $state('');
  let busy = $state(false);
  $effect(() => { if (!open) typed = ''; });

  async function go() {
    busy = true;
    try { await onconfirm(); } finally { busy = false; open = false; }
  }
</script>

<Dialog bind:open {title}>
  <p class="msg muted">{message}</p>
  {#if requireText}
    <div class="field"><label for="cf">{$t('Saisissez')} <b>{requireText}</b> {$t('pour confirmer')}</label><input id="cf" autocomplete="off" bind:value={typed} placeholder={requireText} /></div>
  {/if}
  <div class="actions">
    <button class="btn" onclick={() => (open = false)}>{$t('Annuler')}</button>
    <button class="btn {danger ? 'primary danger-solid' : 'primary'}" disabled={busy || (!!requireText && typed !== requireText)} onclick={go}>{confirmLabel || $t('Confirmer')}</button>
  </div>
</Dialog>

<style>
  .msg { margin: 0 0 16px; font-size: 14px; }
  .actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 6px; }
  .danger-solid { background: var(--down); }
  .danger-solid:hover { background: var(--down); }
</style>
