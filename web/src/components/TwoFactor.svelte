<script lang="ts">
  import QRCode from 'qrcode';
  import CopyButton from './CopyButton.svelte';
  import Section from './Section.svelte';
  import { ApiError, get, post } from '../lib/api';
  import { t, tr } from '../lib/i18n';
  import { me } from '../lib/store';
  import type { Account } from '../lib/types';
  import { cleanCode, codeProblem, recoveryText, twoFactorApiError } from '../lib/twofactor';
  import { pushToast } from '../lib/toast';

  type Step = 'idle' | 'setup' | 'codes' | 'disable' | 'regen';
  let step = $state<Step>('idle');
  let secret = $state('');
  let qr = $state('');
  let code = $state('');
  let password = $state('');
  let codes = $state<string[]>([]);
  let error = $state('');
  let busy = $state(false);

  const enabled = $derived(!!$me?.two_factor);

  async function refreshMe() {
    try { me.set(await get<Account>('/api/auth/me')); } catch { /* keep the old state */ }
  }
  function reset(to: Step = 'idle') {
    step = to; code = ''; password = ''; error = '';
  }
  async function run(fn: () => Promise<void>) {
    busy = true; error = '';
    try { await fn(); } catch (err) {
      error = err instanceof ApiError ? twoFactorApiError(err.status, err.raw) : tr('Erreur réseau');
    } finally { busy = false; }
  }

  const start = () => run(async () => {
    const r = await post<{ secret: string; uri: string }>('/api/auth/2fa/setup');
    secret = r.secret;
    qr = await QRCode.toString(r.uri, { type: 'svg', margin: 1, width: 176 });
    reset('setup');
  });
  const enable = (e: SubmitEvent) => {
    e.preventDefault();
    error = codeProblem(code) ?? '';
    if (error) return;
    return run(async () => {
      const r = await post<{ recovery_codes: string[] }>('/api/auth/2fa/enable', { code: cleanCode(code) });
      codes = r.recovery_codes;
      await refreshMe();
      reset('codes');
    });
  };
  const disable = (e: SubmitEvent) => {
    e.preventDefault();
    error = codeProblem(code) ?? '';
    if (error) return;
    return run(async () => {
      await post('/api/auth/2fa/disable', { password, code: cleanCode(code) });
      await refreshMe();
      reset();
      pushToast(tr('Double authentification désactivée.'));
    });
  };
  const regen = (e: SubmitEvent) => {
    e.preventDefault();
    return run(async () => {
      const r = await post<{ recovery_codes: string[] }>('/api/auth/2fa/recovery', { password });
      codes = r.recovery_codes;
      reset('codes');
    });
  };
  function download() {
    const url = URL.createObjectURL(new Blob([recoveryText(codes)], { type: 'text/plain' }));
    const a = document.createElement('a');
    a.href = url; a.download = 'fastanalytics-codes-de-secours.txt'; a.click();
    URL.revokeObjectURL(url);
  }
</script>

<Section title={$t('Double authentification')} desc={$t('Un code à 6 chiffres généré par une application (Aegis, Google Authenticator, 1Password…) est demandé après le mot de passe.')}>
  {#if step === 'codes'}
    <div class="fresh">
      <b>{$t('Conservez ces codes de secours')}</b>
      <p class="muted note">{$t("Chacun ne sert qu'une fois, si vous perdez votre téléphone. Ils ne seront plus affichés.")}</p>
      <ul class="codes">{#each codes as c (c)}<li><code>{c}</code></li>{/each}</ul>
      <div class="row">
        <CopyButton text={codes.join('\n')} label={$t('Copier')} />
        <button class="btn" type="button" onclick={download}>{$t('Télécharger')}</button>
        <button class="btn primary" type="button" onclick={() => reset()}>{$t("J'ai conservé mes codes")}</button>
      </div>
    </div>
  {:else if step === 'setup'}
    <form class="setup" onsubmit={enable}>
      <div class="qr" aria-label={$t('QR code à scanner')}>{@html qr}</div>
      <div class="side">
        <p>{$t('1. Scannez ce QR code avec votre application.')}</p>
        <p class="muted">{$t('Impossible de scanner ? Saisissez cette clé :')} <code class="key">{secret}</code></p>
        <p>{$t('2. Saisissez le code à 6 chiffres affiché.')}</p>
        <div class="field"><label for="tf-code">{$t('Code')}</label><input id="tf-code" inputmode="numeric" autocomplete="one-time-code" required bind:value={code} /></div>
        {#if error}<p class="error" role="alert">{error}</p>{/if}
        <div class="row">
          <button class="btn primary" disabled={busy}>{$t('Activer')}</button>
          <button class="btn" type="button" onclick={() => reset()}>{$t('Annuler')}</button>
        </div>
      </div>
    </form>
  {:else if enabled}
    <p class="status"><span class="badge accent">{$t('Activée')}</span></p>
    {#if step === 'disable'}
      <form class="pw" onsubmit={disable}>
        <div class="field"><label for="d-pw">{$t('Mot de passe')}</label><input id="d-pw" type="password" autocomplete="current-password" required bind:value={password} /></div>
        <div class="field"><label for="d-code">{$t("Code de l'application ou code de secours")}</label><input id="d-code" autocomplete="one-time-code" required bind:value={code} /></div>
        {#if error}<p class="error" role="alert">{error}</p>{/if}
        <div class="row"><button class="btn danger" disabled={busy}>{$t('Désactiver')}</button><button class="btn" type="button" onclick={() => reset()}>{$t('Annuler')}</button></div>
      </form>
    {:else if step === 'regen'}
      <form class="pw" onsubmit={regen}>
        <p class="muted">{$t('Les codes de secours actuels cesseront de fonctionner.')}</p>
        <div class="field"><label for="r-pw">{$t('Mot de passe')}</label><input id="r-pw" type="password" autocomplete="current-password" required bind:value={password} /></div>
        {#if error}<p class="error" role="alert">{error}</p>{/if}
        <div class="row"><button class="btn primary" disabled={busy}>{$t('Générer de nouveaux codes')}</button><button class="btn" type="button" onclick={() => reset()}>{$t('Annuler')}</button></div>
      </form>
    {:else}
      <div class="row">
        <button class="btn" type="button" onclick={() => reset('regen')}>{$t('Nouveaux codes de secours')}</button>
        <button class="btn" type="button" onclick={() => reset('disable')}>{$t('Désactiver')}</button>
      </div>
    {/if}
  {:else}
    <p class="muted none">{$t('Désactivée. Ajoutez une seconde étape à la connexion.')}</p>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <button class="btn primary" type="button" disabled={busy} onclick={start}>{$t('Activer')}</button>
  {/if}
</Section>

<style>
  .row { display: flex; gap: 10px; flex-wrap: wrap; margin-top: 14px; }
  .status { margin: 0 0 4px; }
  .none { margin: 0 0 14px; font-size: 14px; }
  .fresh { padding: 14px; border-radius: var(--r-md); background: var(--accent-soft); }
  .fresh b { display: block; margin-bottom: 4px; font-size: 13.5px; }
  .note { margin: 0 0 12px; font-size: 13px; }
  .codes { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 6px 14px; }
  .codes code, .key { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 13.5px; }
  .key { word-break: break-all; user-select: all; }
  .setup { display: grid; grid-template-columns: auto 1fr; gap: 22px; align-items: start; }
  .qr { background: #fff; padding: 8px; border-radius: var(--r-md); line-height: 0; width: 192px; height: 192px; }
  .qr :global(svg) { width: 100%; height: 100%; }
  .side p { margin: 0 0 10px; font-size: 14px; }
  .pw { max-width: 420px; margin-top: 8px; }
  @media (max-width: 560px) { .setup { grid-template-columns: 1fr; } }
</style>
