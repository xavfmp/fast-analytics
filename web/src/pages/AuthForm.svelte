<script lang="ts">
  import Eye from '@lucide/svelte/icons/eye';
  import KeyRound from '@lucide/svelte/icons/key-round';
  import EyeOff from '@lucide/svelte/icons/eye-off';
  import Logo from '../components/Logo.svelte';
  import { ApiError, get, post } from '../lib/api';
  import { t, tr } from '../lib/i18n';
  import { authStatus, me, navigate, route } from '../lib/store';
  import type { Account } from '../lib/types';
  import { registerApiError } from '../lib/register';
  import { cleanCode, codeProblem, twoFactorApiError } from '../lib/twofactor';
  import { assertionToJSON, passkeyErrorMessage, passkeysSupported, requestOptions } from '../lib/passkeys';

  let { mode }: { mode: 'login' | 'setup' | 'register' } = $props();

  const copy = $derived({
    login: { title: $t('Connexion'), lead: $t('Retrouvez les statistiques de vos sites.'), cta: $t('Se connecter'), url: '/api/auth/login' },
    setup: { title: $t('Créer le premier compte'), lead: $t("Ce compte administrera l'instance. Il ne peut être créé qu'une seule fois."), cta: $t('Créer le compte administrateur'), url: '/api/auth/setup' },
    register: { title: $t('Créer un compte'), lead: $t('Vous avez été invité à rejoindre cette instance.'), cta: $t("S'inscrire"), url: '/api/auth/register' },
  });
  const c = $derived(mode === 'register' && $authStatus?.registration === 'open'
    ? { ...copy.register, lead: $t('Créez votre compte pour suivre vos sites.') }
    : copy[mode]);

  let email = $state('');
  let password = $state('');
  let error = $state('');
  let busy = $state(false);
  let show = $state(false);
  let ticket = $state('');
  let sent = $state(false);
  let code = $state('');

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      const body: Record<string, string> = { email, password };
      if (mode === 'register') body.invite = $route.query.get('invite') ?? '';
      const acc = await post<Account & { ticket?: string; verify?: boolean }>(c.url, body);
      if (acc.verify) { sent = true; password = ''; return; }
      if (acc.ticket) { ticket = acc.ticket; password = ''; return; }
      me.set(acc);
      try { authStatus.set(await get('/api/auth/status')); } catch { /* not critical */ }
      navigate('/');
    } catch (err) {
      error = err instanceof ApiError ? (mode === 'register' ? registerApiError(err.status, err.raw) : err.message) : tr('Erreur réseau');
    } finally {
      busy = false;
    }
  }

  async function usePasskey() {
    busy = true;
    error = '';
    try {
      const begin = await post<{ session: string; options: unknown }>('/api/auth/passkey/begin');
      const cred = (await navigator.credentials.get({ publicKey: requestOptions(begin.options) })) as PublicKeyCredential | null;
      if (!cred) throw new Error('no credential');
      const acc = await post<Account>(`/api/auth/passkey/finish?session=${encodeURIComponent(begin.session)}`, assertionToJSON(cred));
      me.set(acc);
      try { authStatus.set(await get('/api/auth/status')); } catch { /* not critical */ }
      navigate('/');
    } catch (err) {
      error = passkeyErrorMessage(err);
    } finally {
      busy = false;
    }
  }

  async function submitCode(e: SubmitEvent) {
    e.preventDefault();
    error = codeProblem(code) ?? '';
    if (error) return;
    busy = true;
    try {
      const acc = await post<Account>('/api/auth/login/2fa', { ticket, code: cleanCode(code) });
      me.set(acc);
      try { authStatus.set(await get('/api/auth/status')); } catch { /* not critical */ }
      navigate('/');
    } catch (err) {
      error = err instanceof ApiError ? twoFactorApiError(err.status, err.raw) : tr('Erreur réseau');
      if (err instanceof ApiError && err.status === 401 && err.raw.includes('expired')) { ticket = ''; code = ''; }
    } finally {
      busy = false;
    }
  }
</script>

<main class="wrap">
  {#if sent}
  <div class="card box">
    <div class="brand"><Logo size={36} /></div>
    <h1>{$t('Vérifiez votre boîte mail')}</h1>
    <p class="muted lead">{$t('Nous avons envoyé un lien de confirmation à')} <strong>{email}</strong>. {$t('Ouvrez-le dans les 24 heures pour activer votre compte.')}</p>
    <p class="back"><a href="#/register" onclick={() => { sent = false; }}>{$t('Utiliser une autre adresse')}</a></p>
  </div>
  {:else if ticket}
  <form class="card box" onsubmit={submitCode}>
    <div class="brand"><Logo size={36} /></div>
    <h1>{$t('Double authentification')}</h1>
    <p class="muted lead">{$t("Saisissez le code à 6 chiffres de votre application d'authentification, ou un code de secours.")}</p>
    <div class="field">
      <label for="code">{$t('Code')}</label>
      <input id="code" inputmode="text" autocomplete="one-time-code" autocapitalize="off" spellcheck="false" required bind:value={code} />
    </div>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <button class="btn primary go" disabled={busy}>{#if busy}<span class="spin"></span>{/if}{$t('Valider')}</button>
    <p class="back"><a href="#/login" onclick={() => { ticket = ''; code = ''; error = ''; }}>{$t('Retour')}</a></p>
  </form>
  {:else}
  <form class="card box" onsubmit={submit}>
    <div class="brand"><Logo size={36} /></div>
    <h1>{c.title}</h1>
    <p class="muted lead">{c.lead}</p>
    <div class="field">
      <label for="email">{$t('E-mail')}</label>
      <input id="email" type="email" autocomplete="username" required bind:value={email} />
    </div>
    <div class="field">
      <label for="pw">{$t('Mot de passe')}{mode === 'login' ? '' : ' ' + $t('(10 caractères minimum)')}</label>
      <div class="pw">
        <input id="pw" type={show ? 'text' : 'password'} autocomplete={mode === 'login' ? 'current-password' : 'new-password'} required minlength={mode === 'login' ? 1 : 10} bind:value={password} />
        <button type="button" class="eye" aria-label={show ? $t('Masquer le mot de passe') : $t('Afficher le mot de passe')} aria-pressed={show} onclick={() => (show = !show)}>
          {#if show}<EyeOff size={16} />{:else}<Eye size={16} />{/if}
        </button>
      </div>
    </div>
    {#if mode === 'login' && $authStatus?.mail}<p class="forgot"><a href="#/forgot">{$t('Mot de passe oublié ?')}</a></p>{/if}
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <button class="btn primary go" disabled={busy}>{#if busy}<span class="spin"></span>{/if}{c.cta}</button>
    {#if mode === 'login' && $authStatus?.passkeys && passkeysSupported()}
      <div class="or" aria-hidden="true"><span>{$t('ou')}</span></div>
      <button class="btn go key" type="button" disabled={busy} onclick={usePasskey}><KeyRound size={16} />{$t('Se connecter avec une passkey')}</button>
    {/if}
  </form>
  {/if}
</main>

<style>
  .wrap { min-height: calc(100vh - 120px); display: grid; place-items: center; padding: 24px; }
  .box { width: 100%; max-width: 400px; padding: 32px 32px 28px; box-shadow: var(--shadow-md); }
  .brand { margin-bottom: 18px; }
  h1 { font-size: 21px; }
  .lead { margin: 6px 0 22px; font-size: 14px; }
  .pw { position: relative; }
  .pw input { padding-right: 40px; }
  .eye { position: absolute; right: 4px; top: 50%; transform: translateY(-50%); border: 0; background: none; color: var(--ink-3); padding: 7px; border-radius: 6px; cursor: pointer; display: grid; }
  .eye:hover { color: var(--ink); background: var(--wash); }
  .forgot { margin: -6px 0 14px; font-size: 13px; text-align: right; }
  .back { margin: 16px 0 0; text-align: center; font-size: 13.5px; }
  .or { display: flex; align-items: center; gap: 10px; margin: 14px 0 12px; color: var(--ink-3); font-size: 12.5px; }
  .or::before, .or::after { content: ''; flex: 1; height: 1px; background: var(--line); }
  .key { display: flex; align-items: center; justify-content: center; gap: 8px; margin-top: 0; }
  .go { width: 100%; padding: 10px 14px; margin-top: 4px; }
</style>
