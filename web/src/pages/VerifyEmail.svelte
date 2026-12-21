<script lang="ts">
  import { onMount } from 'svelte';
  import Logo from '../components/Logo.svelte';
  import { ApiError, get, post } from '../lib/api';
  import { t, tr } from '../lib/i18n';
  import { verifyApiError } from '../lib/register';
  import { authStatus, me, navigate, route } from '../lib/store';
  import type { Account } from '../lib/types';

  const token = $derived($route.query.get('token') ?? '');
  let error = $state('');

  onMount(async () => {
    if (!token) { error = tr('Ce lien est incomplet. Recommencez votre inscription.'); return; }
    try {
      me.set(await post<Account>('/api/auth/verify', { token }));
      try { authStatus.set(await get('/api/auth/status')); } catch { /* not critical */ }
      navigate('/');
    } catch (err) {
      error = err instanceof ApiError ? verifyApiError(err.status, err.raw) : tr('Erreur réseau');
    }
  });
</script>

<main class="wrap">
  <div class="card box">
    <div class="brand"><Logo size={36} /></div>
    {#if error}
      <h1>{$t('Confirmation impossible')}</h1>
      <p class="error" role="alert">{error}</p>
      <a class="btn go" href="#/register">{$t('Créer un compte')}</a>
      <p class="back"><a href="#/login">{$t('Se connecter')}</a></p>
    {:else}
      <h1>{$t('Confirmation en cours…')}</h1>
      <p class="muted lead" aria-busy="true">{$t('Nous activons votre compte.')}</p>
    {/if}
  </div>
</main>

<style>
  .wrap { min-height: calc(100vh - 120px); display: grid; place-items: center; padding: 24px; }
  .box { width: 100%; max-width: 400px; padding: 32px 32px 28px; box-shadow: var(--shadow-md); }
  .brand { margin-bottom: 18px; }
  h1 { font-size: 21px; }
  .lead { margin: 6px 0 0; font-size: 14px; }
  .go { display: block; text-align: center; margin-top: 14px; }
  .back { margin: 16px 0 0; text-align: center; font-size: 13.5px; }
</style>
