<script lang="ts">
  import { flip } from 'svelte/animate';
  import ConfirmDialog from '../components/ConfirmDialog.svelte';
  import CopyButton from '../components/CopyButton.svelte';
  import Section from '../components/Section.svelte';
  import Passkeys from '../components/Passkeys.svelte';
  import TwoFactor from '../components/TwoFactor.svelte';
  import { ApiError, del, get, post } from '../lib/api';
  import { monogram } from '../lib/avatar';
  import { passwordApiError, passwordProblem } from '../lib/password';
  import { me } from '../lib/store';
  import { pushToast } from '../lib/toast';

  interface Tok { id: number; name: string; created_at: string; last_used_at?: string }
  let tokens = $state<Tok[]>([]);
  let loaded = $state(false);
  let name = $state('');
  let fresh = $state('');
  let error = $state('');
  let revoking = $state<Tok | null>(null);
  let askRevoke = $state(false);
  const m = $derived(monogram($me?.email ?? ''));

  let curPw = $state('');
  let newPw = $state('');
  let confirmPw = $state('');
  let pwError = $state('');
  let pwBusy = $state(false);
  async function changePassword(e: SubmitEvent) {
    e.preventDefault();
    pwError = passwordProblem(curPw, newPw, confirmPw) ?? '';
    if (pwError) return;
    pwBusy = true;
    try {
      await post('/api/auth/password', { current: curPw, new: newPw });
      curPw = newPw = confirmPw = '';
      pushToast('Mot de passe modifié. Vos autres sessions ont été déconnectées.');
    } catch (err) {
      pwError = passwordApiError(err instanceof ApiError ? err.status : 0);
    } finally {
      pwBusy = false;
    }
  }

  async function refresh() { tokens = await get<Tok[]>('/api/tokens'); loaded = true; }
  $effect(() => { refresh().catch(() => (loaded = true)); });

  async function create(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    try {
      const r = await post<{ token: string }>('/api/tokens', { name });
      fresh = r.token;
      name = '';
      await refresh();
      pushToast('Jeton créé.');
    } catch (err) {
      error = err instanceof ApiError ? err.message : 'Erreur réseau : réessayez dans un instant.';
    }
  }
  function ask(t: Tok) { revoking = t; askRevoke = true; }
  async function revoke() {
    if (!revoking) return;
    try {
      await del(`/api/tokens/${revoking.id}`);
      await refresh();
      pushToast(`Jeton « ${revoking.name} » révoqué.`);
    } catch (err) {
      pushToast(err instanceof ApiError ? err.message : 'Révocation impossible.', 'error');
    }
  }
  const fmt = (s?: string) => (s ? new Date(s).toLocaleString('fr-FR', { dateStyle: 'medium', timeStyle: 'short' }) : 'jamais');
</script>

<main class="page">
  <h1>Compte</h1>

  <Section title="Profil">
    <div class="me">
      <span class="av" style:--h={m.hue} aria-hidden="true">{m.letter}</span>
      <div><b>{$me?.email}</b><div><span class="badge {$me?.role === 'admin' ? 'accent' : ''}">{$me?.role === 'admin' ? 'Administrateur' : 'Utilisateur'}</span></div></div>
    </div>
  </Section>

  <Section title="Mot de passe" desc="Après le changement, vos autres appareils sont déconnectés.">
    <form class="pw" onsubmit={changePassword}>
      <input type="email" autocomplete="username" value={$me?.email ?? ''} hidden readonly />
      <div class="field"><label for="pw-cur">Mot de passe actuel</label><input id="pw-cur" type="password" autocomplete="current-password" required bind:value={curPw} /></div>
      <div class="field"><label for="pw-new">Nouveau mot de passe</label><input id="pw-new" type="password" autocomplete="new-password" minlength="10" maxlength="256" required bind:value={newPw} /></div>
      <div class="field"><label for="pw-conf">Confirmer le nouveau mot de passe</label><input id="pw-conf" type="password" autocomplete="new-password" required bind:value={confirmPw} /></div>
      <p class="muted hint">10 caractères minimum.</p>
      {#if pwError}<p class="error" role="alert">{pwError}</p>{/if}
      <button class="btn primary" disabled={pwBusy}>{pwBusy ? 'Modification…' : 'Changer le mot de passe'}</button>
    </form>
  </Section>

  <Passkeys />

  <TwoFactor />

  <Section title="Jetons d'API" desc="Utilisez-les avec l'en-tête Authorization: Bearer pour lire vos statistiques depuis un script.">
    {#snippet actions()}<a class="btn" href="#/api">Documentation de l'API</a>{/snippet}
    {#if fresh}
      <div class="fresh" role="status">
        <b>Copiez ce jeton maintenant : il ne sera plus affiché.</b>
        <pre class="pre">{fresh}</pre>
        <CopyButton text={fresh} label="Copier le jeton" />
      </div>
    {/if}
    {#if tokens.length}
      <table class="table">
        <thead><tr><th>Nom</th><th>Dernière utilisation</th><th></th></tr></thead>
        <tbody>
          {#each tokens as t (t.id)}
            <tr animate:flip={{ duration: 160 }}><td>{t.name}</td><td class="muted">{fmt(t.last_used_at)}</td><td class="r"><button class="btn ghost danger" onclick={() => ask(t)}>Révoquer</button></td></tr>
          {/each}
        </tbody>
      </table>
    {:else if loaded}
      <p class="muted none">Aucun jeton pour l'instant.</p>
    {/if}
    <form class="inline" onsubmit={create}>
      <input class="input" aria-label="Nom du jeton" placeholder="Nom du jeton, par exemple « script de sauvegarde »" required maxlength="100" bind:value={name} />
      <button class="btn primary">Créer un jeton</button>
    </form>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
  </Section>
</main>

<ConfirmDialog bind:open={askRevoke} title="Révoquer ce jeton ?" message="Les scripts qui utilisent « {revoking?.name} » cesseront de fonctionner immédiatement." confirmLabel="Révoquer" danger onconfirm={revoke} />

<style>
  .page > :global(*) { min-width: 0; }
  .page { max-width: 1080px; margin: 0 auto; padding: 32px 20px 56px; display: grid; gap: 16px; }
  h1 { font-size: 24px; }
  .me { display: flex; align-items: center; gap: 14px; }
  .av { width: 44px; height: 44px; border-radius: 50%; display: grid; place-items: center; font-weight: 650; font-size: 18px; color: hsl(var(--h) 55% 34%); background: hsl(var(--h) 70% 88%); }
  :global([data-theme='dark']) .av { color: hsl(var(--h) 80% 82%); background: hsl(var(--h) 40% 24%); }
  .me .badge { margin-top: 3px; }
  .fresh { margin-bottom: 18px; padding: 14px; border-radius: var(--r-md); background: var(--accent-soft); }
  .fresh b { display: block; margin-bottom: 8px; font-size: 13.5px; }
  .none { margin: 0 0 14px; font-size: 14px; }
  .inline { display: flex; gap: 10px; flex-wrap: wrap; margin-top: 14px; }
  .inline input { flex: 1; min-width: 220px; }
  .error { margin: 10px 0 0; }
  .pw { max-width: 420px; }
  .hint { margin: -6px 0 12px; font-size: 13px; }
</style>
