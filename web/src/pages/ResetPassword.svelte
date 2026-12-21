<script lang="ts">
  import Logo from '../components/Logo.svelte';
  import { ApiError, post } from '../lib/api';
  import { t, tr } from '../lib/i18n';
  import { newPasswordProblem, resetApiError } from '../lib/password';
  import { pushToast } from '../lib/toast';
  import { navigate, route } from '../lib/store';

  const token = $derived($route.query.get('token') ?? '');
  let next = $state('');
  let confirm = $state('');
  let busy = $state(false);
  let error = $state('');
  let badLink = $state(false);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    error = newPasswordProblem(next, confirm) ?? '';
    badLink = false;
    if (error) return;
    busy = true;
    try {
      await post('/api/auth/reset', { token, password: next });
      pushToast(tr('Mot de passe modifié. Connectez-vous avec le nouveau.'));
      navigate('/login');
    } catch (err) {
      error = err instanceof ApiError ? resetApiError(err.status, err.raw) : tr('Erreur réseau');
      badLink = err instanceof ApiError && err.status === 400 && err.raw.includes('reset link');
    } finally {
      busy = false;
    }
  }
</script>

<main class="wrap">
  <form class="card box" onsubmit={submit}>
    <div class="brand"><Logo size={36} /></div>
    <h1>{$t('Nouveau mot de passe')}</h1>
    {#if !token}
      <p class="error" role="alert">{$t('Ce lien est incomplet. Refaites une demande de réinitialisation.')}</p>
      <a class="btn go" href="#/forgot">{$t('Demander un nouveau lien')}</a>
    {:else}
      <p class="muted lead">{$t('Choisissez un mot de passe de 10 caractères minimum. Vos appareils connectés seront déconnectés.')}</p>
      <div class="field">
        <label for="new">{$t('Nouveau mot de passe')}</label>
        <input id="new" type="password" autocomplete="new-password" minlength="10" maxlength="256" required bind:value={next} />
      </div>
      <div class="field">
        <label for="conf">{$t('Confirmer le mot de passe')}</label>
        <input id="conf" type="password" autocomplete="new-password" required bind:value={confirm} />
      </div>
      {#if error}
        <p class="error" role="alert">{error}</p>
        {#if badLink}<p class="back"><a href="#/forgot">{$t('Demander un nouveau lien')}</a></p>{/if}
      {/if}
      <button class="btn primary go" disabled={busy}>{#if busy}<span class="spin"></span>{/if}{$t('Changer le mot de passe')}</button>
    {/if}
  </form>
</main>

<style>
  .wrap { min-height: calc(100vh - 120px); display: grid; place-items: center; padding: 24px; }
  .box { width: 100%; max-width: 400px; padding: 32px 32px 28px; box-shadow: var(--shadow-md); }
  .brand { margin-bottom: 18px; }
  h1 { font-size: 21px; margin-bottom: 6px; }
  .lead { margin: 6px 0 22px; font-size: 14px; }
  .go { width: 100%; padding: 10px 14px; margin-top: 4px; text-align: center; }
  .back { margin: 0 0 12px; font-size: 13.5px; }
</style>
