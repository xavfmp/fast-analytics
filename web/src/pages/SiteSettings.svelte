<script lang="ts">
  import ConfirmDialog from '../components/ConfirmDialog.svelte';
  import CopyButton from '../components/CopyButton.svelte';
  import Section from '../components/Section.svelte';
  import { pushToast } from '../lib/toast';
  import { ApiError, del, get, patch, post } from '../lib/api';
  import { navigate, sites } from '../lib/store';
  import type { Site } from '../lib/types';

  let { id, onchange }: { id: number; onchange: (s: Site) => void } = $props();

  const zones: string[] = (Intl as unknown as { supportedValuesOf?: (k: string) => string[] }).supportedValuesOf?.('timeZone') ?? ['UTC'];
  let site = $state<Site | null>(null);
  let domain = $state('');
  let timezone = $state('UTC');
  let error = $state('');
  let askDelete = $state(false);

  async function refresh() {
    site = await get<Site>(`/api/sites/${id}`);
    domain = site.domain;
    timezone = site.timezone;
    onchange(site);
    sites.set(await get<Site[]>('/api/sites'));
  }
  $effect(() => {
    id;
    refresh().catch((e) => (error = e instanceof ApiError ? e.message : 'Chargement impossible'));
  });

  const snippet = $derived(site ? `<script defer data-domain="${site.domain}" src="${location.origin}/a.js"><\/script>` : '');
  const shareUrl = $derived(site?.public_token ? `${location.origin}/#/public/${site.public_token}` : '');

  async function run(f: () => Promise<unknown>, ok: string) {
    error = '';
    try {
      await f();
      if (ok) pushToast(ok);
    } catch (e) {
      error = e instanceof ApiError ? e.message : 'Erreur réseau : réessayez dans un instant.';
      pushToast(error, 'error');
    }
  }
  const save = (e: SubmitEvent) => {
    e.preventDefault();
    return run(async () => { await patch(`/api/sites/${id}`, { domain, timezone }); await refresh(); }, 'Enregistré.');
  };
  const share = () => run(async () => { await post(`/api/sites/${id}/share`); await refresh(); }, 'Lien public activé.');
  const unshare = () => run(async () => { await del(`/api/sites/${id}/share`); await refresh(); }, 'Lien public désactivé.');
  const remove = () => run(async () => {
    await del(`/api/sites/${id}`);
    sites.set(await get<Site[]>('/api/sites'));
    navigate('/');
  }, '');
</script>

{#if site}
  <div class="stack">
    <form onsubmit={save}>
      <Section title="Général">
        <div class="cols">
          <div class="field"><label for="d">Domaine</label><input id="d" required bind:value={domain} /></div>
          <div class="field">
            <label for="z">Fuseau horaire</label>
            <select id="z" bind:value={timezone}>{#each zones as z (z)}<option value={z}>{z}</option>{/each}</select>
          </div>
        </div>
        <p class="muted hint">Le fuseau détermine le début des journées et des heures dans le tableau de bord.</p>
        <button class="btn primary">Enregistrer</button>
      </Section>
    </form>

    <Section title="Installation" desc="Collez ce script dans le <head> de {site.domain}. Il pèse moins de 1 Ko, n'utilise aucun cookie et respecte « Do Not Track ».">
      <pre class="pre">{snippet}</pre>
      <CopyButton text={snippet} label="Copier le script" />
    </Section>

    <Section title="Lien public en lecture seule" desc="Toute personne disposant du lien voit les statistiques de ce site, sans compte.">
      {#if site.public_token}
        <pre class="pre">{shareUrl}</pre>
        <div class="row">
          <CopyButton text={shareUrl} label="Copier le lien" />
          <button class="btn" onclick={unshare}>Désactiver le lien</button>
        </div>
      {:else}
        <button class="btn" onclick={share}>Créer un lien public</button>
      {/if}
    </Section>

    <Section title="Supprimer le site" desc="Supprime définitivement toutes les statistiques de ce site. Cette action est irréversible." tone="danger">
      <button class="btn danger" onclick={() => (askDelete = true)}>Supprimer {site.domain}…</button>
    </Section>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
  </div>

  <ConfirmDialog bind:open={askDelete} title="Supprimer {site.domain} ?" message="Toutes les statistiques de ce site seront supprimées définitivement." confirmLabel="Supprimer définitivement" danger requireText={site.domain} onconfirm={remove} />
{:else if error}
  <p class="error" role="alert">{error}</p>
{/if}

<style>
  .stack { display: grid; gap: 14px; }
  .stack > :global(*) { min-width: 0; }
  .cols { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
  @media (max-width: 640px) { .cols { grid-template-columns: 1fr; } }
  .hint { margin: -4px 0 14px; font-size: 13px; }
  .row { display: flex; gap: 10px; flex-wrap: wrap; align-items: center; }
  .error { margin: 0; }
</style>
