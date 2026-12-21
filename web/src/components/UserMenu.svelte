<script lang="ts">
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import LogOut from '@lucide/svelte/icons/log-out';
  import Shield from '@lucide/svelte/icons/shield';
  import User from '@lucide/svelte/icons/user';
  import { monogram } from '../lib/avatar';
  import { t } from '../lib/i18n';

  let { email, role, onlogout }: { email: string; role: string; onlogout: () => void } = $props();

  let open = $state(false);
  let root = $state<HTMLElement>();
  const m = $derived(monogram(email));

  function close() { open = false; }
  function onkey(e: KeyboardEvent) {
    if (e.key === 'Escape' && open) { close(); root?.querySelector('button')?.focus(); }
  }
  function onwindowclick(e: MouseEvent) {
    if (open && root && !root.contains(e.target as Node)) close();
  }
  function arrows(e: KeyboardEvent) {
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
    const items = [...(root?.querySelectorAll<HTMLElement>('[role=menuitem]') ?? [])];
    const i = items.indexOf(document.activeElement as HTMLElement);
    items[(i + (e.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length]?.focus();
    e.preventDefault();
  }
</script>

<svelte:window onkeydown={onkey} onclick={onwindowclick} />

<div class="um" bind:this={root}>
  <button class="trigger" aria-haspopup="menu" aria-expanded={open} onclick={() => (open = !open)}>
    <span class="av" style:--h={m.hue}>{m.letter}</span>
    <span class="mail">{email}</span>
    <ChevronDown size={14} />
  </button>
  {#if open}
    <!-- svelte-ignore a11y_interactive_supports_focus -->
    <div class="menu card" role="menu" onkeydown={arrows}>
      <div class="who"><b>{email}</b><span class="muted">{role === 'admin' ? $t('Administrateur') : $t('Membre')}</span></div>
      <a role="menuitem" href="#/account" onclick={close}><User size={15} />{$t('Compte')}</a>
      {#if role === 'admin'}<a role="menuitem" href="#/admin" onclick={close}><Shield size={15} />{$t('Administration')}</a>{/if}
      <button role="menuitem" onclick={() => { close(); onlogout(); }}><LogOut size={15} />{$t('Déconnexion')}</button>
    </div>
  {/if}
</div>

<style>
  .um { position: relative; }
  .trigger { display: flex; align-items: center; gap: 8px; border: 0; background: transparent; padding: 4px 8px 4px 4px; border-radius: 999px; cursor: pointer; color: var(--ink-2); transition: background var(--dur); }
  .trigger:hover, .trigger[aria-expanded='true'] { background: var(--wash); color: var(--ink); }
  .av { width: 26px; height: 26px; border-radius: 50%; display: grid; place-items: center; font-size: 12px; font-weight: 600; color: hsl(var(--h) 55% 35%); background: hsl(var(--h) 70% 88%); }
  :global([data-theme='dark']) .av { color: hsl(var(--h) 80% 82%); background: hsl(var(--h) 40% 24%); }
  .mail { font-size: 13px; max-width: 180px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .menu { position: absolute; right: 0; top: calc(100% + 6px); min-width: 220px; padding: 6px; display: grid; box-shadow: var(--shadow-md); z-index: 20; animation: pop 140ms var(--ease); transform-origin: top right; }
  @keyframes pop { from { opacity: 0; transform: scale(0.97) translateY(-4px); } }
  .who { display: grid; padding: 8px 10px 10px; border-bottom: 1px solid var(--border); margin-bottom: 4px; font-size: 13px; }
  .who b { overflow: hidden; text-overflow: ellipsis; }
  [role='menuitem'] { display: flex; align-items: center; gap: 9px; padding: 8px 10px; border-radius: var(--r-sm); border: 0; background: none; color: var(--ink); cursor: pointer; font-size: 14px; text-align: left; }
  [role='menuitem']:hover, [role='menuitem']:focus-visible { background: var(--wash); text-decoration: none; outline: none; }
  @media (max-width: 640px) { .mail { display: none; } .trigger { padding: 4px; } }
</style>
