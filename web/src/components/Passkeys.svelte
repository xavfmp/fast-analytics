<script lang="ts">
  import { onMount } from 'svelte';
  import ConfirmDialog from './ConfirmDialog.svelte';
  import Section from './Section.svelte';
  import { del, get, patch, post } from '../lib/api';
  import { intlTag, t, tr } from '../lib/i18n';
  import { attestationToJSON, creationOptions, passkeyErrorMessage, passkeysSupported } from '../lib/passkeys';
  import { authStatus } from '../lib/store';
  import { pushToast } from '../lib/toast';

  interface Pk { id: number; name: string; created_at: string; last_used_at?: string }
  let list = $state<Pk[]>([]);
  let loaded = $state(false);
  let name = $state('');
  let busy = $state(false);
  let error = $state('');
  let renaming = $state<number | null>(null);
  let renameTo = $state('');
  let removing = $state<Pk | null>(null);
  let askRemove = $state(false);

  const available = $derived(!!$authStatus?.passkeys);
  const supported = passkeysSupported();
  const fmt = (s?: string) => (s ? new Date(s).toLocaleString(intlTag(), { dateStyle: 'medium', timeStyle: 'short' }) : tr('jamais'));

  async function load() {
    try { list = await get<Pk[]>('/api/auth/passkeys'); } catch { /* shown empty */ }
    loaded = true;
  }
  onMount(() => { if ($authStatus?.passkeys) load(); });
  $effect(() => { if (available && !loaded) load(); });

  async function add(e: SubmitEvent) {
    e.preventDefault();
    busy = true; error = '';
    try {
      const begin = await post<{ session: string; options: unknown }>('/api/auth/passkeys/begin');
      const cred = (await navigator.credentials.create({ publicKey: creationOptions(begin.options) })) as PublicKeyCredential | null;
      if (!cred) throw new Error('no credential');
      await post(`/api/auth/passkeys/finish?session=${encodeURIComponent(begin.session)}&name=${encodeURIComponent(name.trim())}`, attestationToJSON(cred));
      name = '';
      await load();
      pushToast(tr('Passkey ajoutée.'));
    } catch (err) {
      error = passkeyErrorMessage(err);
    } finally {
      busy = false;
    }
  }
  function startRename(p: Pk) { renaming = p.id; renameTo = p.name; }
  async function saveRename(e: SubmitEvent) {
    e.preventDefault();
    if (renaming === null || !renameTo.trim()) return;
    try {
      await patch(`/api/auth/passkeys/${renaming}`, { name: renameTo.trim() });
      renaming = null;
      await load();
    } catch { error = tr('Renommage impossible, réessayez.'); }
  }
  function ask(p: Pk) { removing = p; askRemove = true; }
  async function remove() {
    if (!removing) return;
    try {
      await del(`/api/auth/passkeys/${removing.id}`);
      await load();
      pushToast(tr('Passkey supprimée.'));
    } catch { error = tr('Suppression impossible, réessayez.'); }
  }
</script>

{#if available}
  <Section title="Passkeys" desc={$t("Connectez-vous avec l'empreinte, le visage ou le code de votre appareil, sans mot de passe ni code à 6 chiffres.")}>
    {#if list.length}
      <ul class="list">
        {#each list as p (p.id)}
          <li>
            {#if renaming === p.id}
              <form class="rename" onsubmit={saveRename}>
                <input class="input" aria-label={$t('Nouveau nom de la passkey')} maxlength="60" required bind:value={renameTo} />
                <button class="btn primary">{$t('Enregistrer')}</button>
                <button class="btn" type="button" onclick={() => (renaming = null)}>{$t('Annuler')}</button>
              </form>
            {:else}
              <div class="who"><b>{p.name}</b><span class="muted">{$t('Ajoutée le {created} · dernière utilisation : {used}', { created: fmt(p.created_at), used: fmt(p.last_used_at) })}</span></div>
              <div class="acts">
                <button class="btn ghost" onclick={() => startRename(p)}>{$t('Renommer')}</button>
                <button class="btn ghost danger" onclick={() => ask(p)}>{$t('Supprimer')}</button>
              </div>
            {/if}
          </li>
        {/each}
      </ul>
    {:else if loaded}
      <p class="muted none">{$t("Aucune passkey pour l'instant.")}</p>
    {/if}
    {#if supported}
      <form class="inline" onsubmit={add}>
        <input class="input" aria-label={$t('Nom de la passkey')} placeholder={$t('Nom, par exemple « MacBook »')} maxlength="60" bind:value={name} />
        <button class="btn primary" disabled={busy}>{$t('Ajouter une passkey')}</button>
      </form>
    {:else}
      <p class="muted none">{$t('Ce navigateur ne gère pas les passkeys.')}</p>
    {/if}
    {#if error}<p class="error" role="alert">{error}</p>{/if}
  </Section>

  <ConfirmDialog bind:open={askRemove} title={$t('Supprimer cette passkey ?')} message={$t('Vous ne pourrez plus vous connecter avec « {name} ». Pensez à la retirer aussi de votre gestionnaire de mots de passe.', { name: removing?.name ?? '' })} confirmLabel={$t('Supprimer')} danger onconfirm={remove} />
{/if}

<style>
  .list { list-style: none; margin: 0 0 14px; padding: 0; display: grid; gap: 10px; }
  .list li { display: flex; justify-content: space-between; align-items: center; gap: 12px; flex-wrap: wrap; padding: 10px 12px; border: 1px solid var(--line); border-radius: var(--r-md); }
  .who { display: grid; gap: 2px; min-width: 0; font-size: 14px; }
  .who .muted { font-size: 12.5px; }
  .acts { display: flex; gap: 4px; }
  .rename { display: flex; gap: 8px; flex-wrap: wrap; width: 100%; }
  .rename input { flex: 1; min-width: 180px; }
  .none { margin: 0 0 14px; font-size: 14px; }
  .inline { display: flex; gap: 10px; flex-wrap: wrap; }
  .inline input { flex: 1; min-width: 220px; }
  .error { margin: 10px 0 0; }
</style>
