<script lang="ts">
  import Logo from '../components/Logo.svelte';
  import { ApiError, post } from '../lib/api';
  import { t, tr } from '../lib/i18n';

  let email = $state('');
  let busy = $state(false);
  let sent = $state(false);
  let error = $state('');

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      await post('/api/auth/forgot', { email });
      sent = true;
    } catch (err) {
      error = err instanceof ApiError && err.status === 404 ? tr("L'envoi d'e-mails n'est pas configuré sur cette instance. Contactez son administrateur.") : tr('Envoi impossible, réessayez.');
    } finally {
      busy = false;
    }
  }
</script>

<main class="wrap">
  <form class="card box" onsubmit={submit}>
    <div class="brand"><Logo size={36} /></div>
    <h1>{$t('Mot de passe oublié')}</h1>
    {#if sent}
      <p class="lead">{$t('Si un compte existe pour')} <b>{email}</b>, {$t("un e-mail avec un lien de réinitialisation vient d'être envoyé. Le lien est valable 1 heure.")}</p>
      <a class="btn go" href="#/login">{$t('Retour à la connexion')}</a>
    {:else}
      <p class="muted lead">{$t("Saisissez l'adresse de votre compte : nous vous enverrons un lien pour choisir un nouveau mot de passe.")}</p>
      <div class="field">
        <label for="email">{$t('E-mail')}</label>
        <input id="email" type="email" autocomplete="username" required bind:value={email} />
      </div>
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <button class="btn primary go" disabled={busy}>{#if busy}<span class="spin"></span>{/if}{$t('Envoyer le lien')}</button>
      <p class="back"><a href="#/login">{$t('Retour à la connexion')}</a></p>
    {/if}
  </form>
</main>

<style>
  .wrap { min-height: calc(100vh - 120px); display: grid; place-items: center; padding: 24px; }
  .box { width: 100%; max-width: 400px; padding: 32px 32px 28px; box-shadow: var(--shadow-md); }
  .brand { margin-bottom: 18px; }
  h1 { font-size: 21px; }
  .lead { margin: 6px 0 22px; font-size: 14px; }
  .go { width: 100%; padding: 10px 14px; margin-top: 4px; text-align: center; }
  .back { margin: 16px 0 0; text-align: center; font-size: 13.5px; }
</style>
