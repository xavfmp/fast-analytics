<script lang="ts">
  import Plus from '@lucide/svelte/icons/plus';
  import X from '@lucide/svelte/icons/x';
  import CopyButton from '../components/CopyButton.svelte';
  import Logo from '../components/Logo.svelte';
  import SiteCard from '../components/SiteCard.svelte';
  import { ApiError, get, post } from '../lib/api';
  import { t, tr } from '../lib/i18n';
  import { authStatus, me, navigate, sites } from '../lib/store';
  import { siteQuota } from '../lib/quota';
  import type { Site } from '../lib/types';

  const zones: string[] = (Intl as unknown as { supportedValuesOf?: (k: string) => string[] }).supportedValuesOf?.('timeZone') ?? ['UTC'];
  let dlg = $state<HTMLDialogElement>();
  let domain = $state('');
  let timezone = $state(Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC');
  let error = $state('');
  let busy = $state(false);
  let created = $state<Site | null>(null);

  const quota = $derived(siteQuota($authStatus?.max_sites, $me?.role, $sites.length));
  const snippet = $derived(created ? `<script defer data-domain="${created.domain}" src="${location.origin}/a.js"><\/script>` : '');

  function openDialog() {
    created = null;
    error = '';
    dlg?.showModal();
    queueMicrotask(() => document.getElementById('dom')?.focus());
  }
  function closeDialog() { dlg?.close(); }

  async function add(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      created = await post<Site>('/api/sites', { domain, timezone });
      domain = '';
      sites.set(await get<Site[]>('/api/sites'));
    } catch (err) {
      error = err instanceof ApiError ? (err.status === 403 ? tr('Limite de sites atteinte : supprimez un site pour en ajouter un autre.') : err.message) : tr('Erreur réseau : réessayez dans un instant.');
    } finally {
      busy = false;
    }
  }
  function open() {
    const id = created!.id;
    closeDialog();
    navigate(`/site/${id}`);
  }
</script>

<main class="page">
  <div class="head">
    <div>
      <h1>{$t('Vos sites')}</h1>
      {#if $sites.length}<p class="muted sub">{quota.limited ? quota.label : $t('{n} site suivi|{n} sites suivis', { n: $sites.length })}</p>{/if}
    </div>
    {#if $sites.length}<button class="btn primary" onclick={openDialog} disabled={quota.full} title={quota.full ? $t('Limite de sites atteinte') : undefined}><Plus size={16} />{$t('Ajouter un site')}</button>{/if}
  </div>

  {#if $sites.length}
    <div class="grid">
      {#each $sites as s (s.id)}<SiteCard site={s} />{/each}
      {#if !quota.full}<button class="card add" onclick={openDialog}><span class="plus"><Plus size={18} /></span>{$t('Ajouter un site')}</button>{/if}
    </div>
  {:else}
    <section class="card welcome">
      <Logo size={44} />
      <h2>{$t('Commencez à mesurer votre audience')}</h2>
      <p class="muted">{$t('Ajoutez votre premier site, collez un script de moins de 1 Ko dans son')} <code>&lt;head&gt;</code> {$t(': pas de cookie, pas de bandeau de consentement.')}</p>
      <button class="btn primary" onclick={openDialog}><Plus size={16} />{$t('Ajouter mon premier site')}</button>
    </section>
  {/if}
</main>

<dialog bind:this={dlg} class="modal card" aria-labelledby="dlg-title" onclick={(e) => { if (e.target === dlg) closeDialog(); }}>
  <button class="close btn ghost" aria-label={$t('Fermer')} onclick={closeDialog}><X size={16} /></button>
  {#if !created}
    <form onsubmit={add}>
      <h2 id="dlg-title">{$t('Ajouter un site')}</h2>
      <p class="muted lead">{$t("Indiquez le domaine à suivre et son fuseau horaire : les statistiques journalières s'y alignent.")}</p>
      <div class="field">
        <label for="dom">{$t('Domaine')}</label>
        <input id="dom" placeholder={$t('exemple.com')} required autocomplete="off" bind:value={domain} />
      </div>
      <div class="field">
        <label for="tz">{$t('Fuseau horaire')}</label>
        <select id="tz" bind:value={timezone}>
          {#each zones as z (z)}<option value={z}>{z}</option>{/each}
        </select>
      </div>
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <div class="actions"><button type="button" class="btn" onclick={closeDialog}>{$t('Annuler')}</button><button class="btn primary" disabled={busy}>{busy ? $t('Ajout…') : $t('Ajouter le site')}</button></div>
    </form>
  {:else}
    <div>
      <h2 id="dlg-title">{$t('Installer sur {domain}', { domain: created.domain })}</h2>
      <p class="muted lead">{$t('Collez ce script dans le')} <code>&lt;head&gt;</code> {$t("de chaque page. Il pèse moins de 1 Ko et n'utilise aucun cookie.")}</p>
      <pre>{snippet}</pre>
      <div class="actions"><CopyButton text={snippet} label={$t('Copier le script')} /><button class="btn primary" onclick={open}>{$t('Ouvrir le tableau de bord')}</button></div>
    </div>
  {/if}
</dialog>

<style>
  .page { max-width: 1080px; margin: 0 auto; padding: 36px 20px 56px; display: grid; gap: 22px; }
  .head { display: flex; justify-content: space-between; align-items: flex-end; gap: 16px; flex-wrap: wrap; }
  h1 { font-size: 24px; }
  .sub { margin: 2px 0 0; font-size: 13.5px; }
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 290px), 1fr)); gap: 14px; }
  .add { display: grid; place-content: center; justify-items: center; gap: 8px; min-height: 150px; border-style: dashed; border-color: var(--border-strong); background: transparent; box-shadow: none; color: var(--ink-2); cursor: pointer; font-weight: 500; transition: border-color var(--dur), color var(--dur), background var(--dur); }
  .add:hover { border-color: var(--accent); color: var(--accent); background: var(--accent-soft); }
  .plus { width: 34px; height: 34px; border-radius: 50%; display: grid; place-items: center; background: var(--wash); }
  .welcome { display: grid; justify-items: center; text-align: center; gap: 12px; padding: 56px 24px; }
  .welcome h2 { font-size: 20px; margin-top: 6px; }
  .welcome p { max-width: 440px; margin: 0; }
  .welcome .btn { margin-top: 6px; }
  .modal { padding: 24px; width: min(460px, calc(100vw - 32px)); margin: auto; color: var(--ink); box-shadow: var(--shadow-md); }
  .modal[open] { animation: rise 200ms var(--ease); }
  .modal::backdrop { background: rgba(10, 10, 20, 0.5); backdrop-filter: blur(2px); animation: fade 200ms; }
  @keyframes rise { from { opacity: 0; transform: translateY(10px) scale(0.985); } }
  @keyframes fade { from { opacity: 0; } }
  .close { position: absolute; top: 10px; right: 10px; padding: 6px; }
  .modal h2 { font-size: 18px; }
  .lead { margin: 6px 0 18px; font-size: 13.5px; }
  .actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 8px; flex-wrap: wrap; }
  pre { background: var(--surface-2); border: 1px solid var(--border); padding: 12px; border-radius: var(--r-sm); overflow-x: auto; font-size: 12.5px; margin: 0 0 14px; }
  code { background: var(--wash); padding: 1px 5px; border-radius: 5px; }
  pre code { background: none; padding: 0; }
</style>
