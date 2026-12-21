<script lang="ts">
  import { onMount } from 'svelte';
  import { fly } from 'svelte/transition';
  import Moon from '@lucide/svelte/icons/moon';
  import Sun from '@lucide/svelte/icons/sun';
  import Logo from './components/Logo.svelte';
  import LangSwitch from './components/LangSwitch.svelte';
  import Toasts from './components/Toasts.svelte';
  import UserMenu from './components/UserMenu.svelte';
  import AuthForm from './pages/AuthForm.svelte';
  import ForgotPassword from './pages/ForgotPassword.svelte';
  import ResetPassword from './pages/ResetPassword.svelte';
  import VerifyEmail from './pages/VerifyEmail.svelte';
  import Home from './pages/Home.svelte';
  import ApiDocs from './pages/ApiDocs.svelte';
  import AccountPage from './pages/Account.svelte';
  import Admin from './pages/Admin.svelte';
  import SiteView from './pages/SiteView.svelte';
  import { get, post, setUnauthorizedHandler } from './lib/api';
  import { t } from './lib/i18n';
  import { prefersReducedMotion } from './lib/motion';
  import { matchSiteRoute } from './lib/nav';
  import { authStatus, me, navigate, route, sites, toggleTheme } from './lib/store';
  import type { Account, Site } from './lib/types';

  onMount(async () => {
    setUnauthorizedHandler(() => {
      me.set(null);
      navigate('/login');
    });
    try { authStatus.set(await get('/api/auth/status')); } catch { /* server unreachable */ }
    try { me.set(await get<Account>('/api/auth/me')); } catch { me.set(null); }
  });

  $effect(() => {
    if ($me) get<Site[]>('/api/sites').then((s) => sites.set(s)).catch(() => {});
  });

  const path = $derived($route.path);
  const siteRoute = $derived(matchSiteRoute(path));
  const siteMatch = $derived(siteRoute?.source.kind === 'site' ? [path, String(siteRoute.source.id)] : null);
  const publicMatch = $derived(siteRoute?.source.kind === 'public');
  const isAuthPage = $derived(['/login', '/setup', '/register', '/forgot', '/reset', '/verify'].includes(path));

  $effect(() => {
    if ($me === undefined) return;
    if (!$me && !isAuthPage && !publicMatch) navigate($authStatus?.needs_setup ? '/setup' : '/login');
    else if ($me && isAuthPage && path !== '/reset' && path !== '/verify') navigate('/');
  });

  let dark = $state(false);
  const readDark = () => (document.documentElement.dataset.theme ?? (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light')) === 'dark';
  onMount(() => { dark = readDark(); });
  function flip() { toggleTheme(); dark = readDark(); }
  const slide = (n: Element) => fly(n, { y: prefersReducedMotion() ? 0 : 6, duration: prefersReducedMotion() ? 0 : 180 });
  const viewKey = $derived(siteRoute ? (siteRoute.source.kind === 'site' ? `s${siteRoute.source.id}` : `p${siteRoute.source.token}`) : path);

  async function logout() {
    try { await post('/api/auth/logout'); } catch { /* already gone */ }
    me.set(null);
    sites.set([]);
    navigate('/login');
  }
</script>

<header class="bar">
  <a class="brand" href="#/"><Logo size={24} /><span class="name">fastanalytics</span></a>
  {#if $me && $sites.length && siteMatch}
    <span class="sep" aria-hidden="true">/</span>
    <select class="pick" aria-label={$t('Site')} value={siteMatch[1]} onchange={(e) => navigate(`/site/${e.currentTarget.value}`)}>
      {#each $sites as s (s.id)}<option value={String(s.id)}>{s.domain}</option>{/each}
    </select>
  {/if}
  <div class="spacer"></div>
  {#if $me}<a class="nav" href="#/" class:on={path === '/'}>{$t('Sites')}</a>{/if}
  <LangSwitch />
  <button class="btn ghost icon" onclick={flip} aria-label={$t('Changer de thème')} title={$t('Changer de thème')}>
    {#if dark}<Sun size={17} />{:else}<Moon size={17} />{/if}
  </button>
  {#if $me}<UserMenu email={$me.email} role={$me.role} onlogout={logout} />{/if}
</header>

{#if $me === undefined}
  <div class="center" aria-busy="true"><Logo size={32} /></div>
{:else}
  {#key viewKey}
    <div class="view" in:slide>
      {#if path === '/forgot'}
        <ForgotPassword />
      {:else if path === '/reset'}
        <ResetPassword />
      {:else if path === '/verify'}
        <VerifyEmail />
      {:else if isAuthPage}
        <AuthForm mode={path === '/setup' ? 'setup' : path === '/register' ? 'register' : 'login'} />
      {:else if siteRoute && (publicMatch || $me)}
        <SiteView source={siteRoute.source} tab={siteRoute.tab} />
      {:else if $me && path === '/account'}
        <AccountPage />
      {:else if $me && path === '/api'}
        <ApiDocs />
      {:else if $me?.role === 'admin' && path === '/admin'}
        <Admin />
      {:else if $me}
        <Home />
      {/if}
    </div>
  {/key}
{/if}

<Toasts />

<footer class="foot muted">
  {$t('Aucun cookie, aucune IP stockée')} · <a href="https://db-ip.com" target="_blank" rel="noopener">IP Geolocation by DB-IP</a>
</footer>

<style>
  .bar { display: flex; align-items: center; gap: 8px; padding: 0 20px; height: 52px; border-bottom: 1px solid var(--border); background: color-mix(in srgb, var(--page) 82%, transparent); backdrop-filter: saturate(1.4) blur(12px); position: sticky; top: 0; z-index: 10; }
  .brand { display: flex; align-items: center; gap: 9px; font-weight: 650; letter-spacing: -0.02em; color: var(--ink); }
  .brand:hover { text-decoration: none; }
  .sep { color: var(--axis); font-size: 18px; margin: 0 2px; }
  .spacer { flex: 1; }
  .pick { padding: 5px 26px 5px 10px; border-radius: var(--r-sm); border: 1px solid transparent; background: transparent; max-width: 240px; font-weight: 500; cursor: pointer; transition: background var(--dur); }
  .pick:hover { background: var(--wash); }
  .nav { padding: 6px 10px; color: var(--ink-2); border-radius: var(--r-sm); font-weight: 500; font-size: 14px; }
  .nav:hover, .nav.on { background: var(--wash); color: var(--ink); text-decoration: none; }
  .icon { padding: 7px; }
  @media (max-width: 640px) {
    .bar { padding: 0 12px; gap: 4px; }
    .pick { max-width: 140px; }
    .name, .sep { display: none; }
  }
  .view { min-height: calc(100vh - 52px - 76px); }
  .center { display: grid; place-items: center; padding: 120px 0; animation: breathe 1.2s ease-in-out infinite alternate; }
  @keyframes breathe { from { opacity: 0.35; } to { opacity: 1; } }
  .foot { text-align: center; font-size: 12.5px; padding: 28px 20px 32px; }
  .foot a { color: inherit; text-decoration: underline; text-decoration-color: var(--axis); }
</style>
