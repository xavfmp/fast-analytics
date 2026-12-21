<script lang="ts">
  import { flip } from 'svelte/animate';
  import CopyButton from '../components/CopyButton.svelte';
  import Dialog from '../components/Dialog.svelte';
  import Section from '../components/Section.svelte';
  import { ApiError, get, patch, post } from '../lib/api';
  import { monogram } from '../lib/avatar';
  import { t, tr } from '../lib/i18n';
  import { me } from '../lib/store';
  import { pushToast } from '../lib/toast';

  interface Acc { id: number; email: string; role: string; disabled: boolean }
  let accounts = $state<Acc[]>([]);
  let invite = $state('');
  let error = $state('');
  let nEmail = $state('');
  let nPw = $state('');
  let nRole = $state('user');
  let pwFor = $state<Acc | null>(null);
  let pwOpen = $state(false);
  let pw = $state('');

  async function refresh() { accounts = await get<Acc[]>('/api/admin/accounts'); }
  $effect(() => { refresh().catch(() => {}); });

  async function run(f: () => Promise<unknown>, ok = '') {
    error = '';
    try { await f(); if (ok) pushToast(ok); } catch (e) {
      const msg = e instanceof ApiError ? e.message : tr('Erreur réseau : réessayez dans un instant.');
      error = msg;
      pushToast(msg, 'error');
    }
  }
  const makeInvite = () => run(async () => {
    const r = await post<{ url: string }>('/api/admin/invites', { role: 'user' });
    invite = r.url.replace(/^https?:\/\/[^/]+/, location.origin);
  }, tr("Lien d'invitation créé."));
  const create = (e: SubmitEvent) => {
    e.preventDefault();
    return run(async () => { await post('/api/admin/accounts', { email: nEmail, password: nPw, role: nRole }); nEmail = ''; nPw = ''; await refresh(); }, tr('Compte créé.'));
  };
  const toggle = (a: Acc) => run(async () => { await patch(`/api/admin/accounts/${a.id}`, { disabled: !a.disabled }); await refresh(); }, a.disabled ? tr('Compte réactivé.') : tr('Compte désactivé.'));
  function askPw(a: Acc) { pwFor = a; pw = ''; pwOpen = true; }
  async function savePw(e: SubmitEvent) {
    e.preventDefault();
    if (!pwFor) return;
    await run(() => patch(`/api/admin/accounts/${pwFor!.id}`, { password: pw }), tr('Mot de passe modifié.'));
    if (!error) pwOpen = false;
  }
</script>

<main class="page">
  <h1>{$t('Administration')}</h1>

  <Section title={$t('Invitation')} desc={$t("Génère un lien d'inscription à usage unique, valable 7 jours.")}>
    <button class="btn" onclick={makeInvite}>{$t("Créer un lien d'invitation")}</button>
    {#if invite}
      <pre class="pre inv">{invite}</pre>
      <CopyButton text={invite} label={$t('Copier le lien')} />
    {/if}
  </Section>

  <Section title={$t('Comptes')}>
    <table class="table">
      <thead><tr><th>{$t('Compte')}</th><th>{$t('Rôle')}</th><th></th></tr></thead>
      <tbody>
        {#each accounts as a (a.id)}
          {@const m = monogram(a.email)}
          <tr class:off={a.disabled} animate:flip={{ duration: 160 }}>
            <td><span class="who"><span class="av" style:--h={m.hue} aria-hidden="true">{m.letter}</span><span class="em">{a.email}</span>{#if a.disabled}<span class="badge down">{$t('Désactivé')}</span>{/if}</span></td>
            <td><span class="badge {a.role === 'admin' ? 'accent' : ''}">{a.role === 'admin' ? $t('Admin') : $t('Utilisateur')}</span></td>
            <td class="r">
              <button class="btn ghost" onclick={() => askPw(a)}>{$t('Mot de passe')}</button>
              {#if a.id !== $me?.id}<button class="btn ghost" onclick={() => toggle(a)}>{a.disabled ? $t('Réactiver') : $t('Désactiver')}</button>{/if}
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  </Section>

  <form onsubmit={create}>
    <Section title={$t('Créer un compte')} desc={$t('Crée directement un compte avec un mot de passe initial.')}>
      <div class="cols">
        <div class="field"><label for="ne">{$t('E-mail')}</label><input id="ne" type="email" required bind:value={nEmail} /></div>
        <div class="field"><label for="np">{$t('Mot de passe (10 caractères minimum)')}</label><input id="np" type="password" minlength="10" autocomplete="new-password" required bind:value={nPw} /></div>
        <div class="field"><label for="nr">{$t('Rôle')}</label><select id="nr" bind:value={nRole}><option value="user">{$t('Utilisateur')}</option><option value="admin">{$t('Admin')}</option></select></div>
      </div>
      <button class="btn primary">{$t('Créer le compte')}</button>
    </Section>
  </form>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</main>

<Dialog bind:open={pwOpen} title={$t('Nouveau mot de passe')}>
  <form onsubmit={savePw}>
    <p class="muted lead">{$t("Pour {email}. Il devra l'utiliser à sa prochaine connexion.", { email: pwFor?.email ?? '' })}</p>
    <div class="field"><label for="pwn">{$t('Mot de passe (10 caractères minimum)')}</label><input id="pwn" type="password" minlength="10" autocomplete="new-password" required bind:value={pw} /></div>
    <div class="actions"><button type="button" class="btn" onclick={() => (pwOpen = false)}>{$t('Annuler')}</button><button class="btn primary">{$t('Enregistrer')}</button></div>
  </form>
</Dialog>

<style>
  .page > :global(*) { min-width: 0; }
  .page { max-width: 1080px; margin: 0 auto; padding: 32px 20px 56px; display: grid; gap: 16px; }
  h1 { font-size: 24px; }
  .inv { margin-top: 14px; }
  .who { display: flex; align-items: center; gap: 10px; min-width: 0; }
  .em { overflow: hidden; text-overflow: ellipsis; }
  .av { width: 28px; height: 28px; border-radius: 50%; display: grid; place-items: center; font-size: 12px; font-weight: 650; flex: none; color: hsl(var(--h) 55% 34%); background: hsl(var(--h) 70% 88%); }
  :global([data-theme='dark']) .av { color: hsl(var(--h) 80% 82%); background: hsl(var(--h) 40% 24%); }
  tr.off .em { opacity: 0.55; }
  .cols { display: grid; grid-template-columns: 2fr 2fr 1fr; gap: 14px; }
  @media (max-width: 700px) { .cols { grid-template-columns: 1fr; } }
  .lead { margin: 0 0 14px; font-size: 14px; }
  .actions { display: flex; justify-content: flex-end; gap: 8px; }
  .error { margin: 0; }
</style>
