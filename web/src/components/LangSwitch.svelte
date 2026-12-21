<script lang="ts">
  import { LOCALES, locale, setLocale, t, type Locale } from '../lib/i18n';
</script>

<select class="lang" aria-label={$t('Langue')} value={$locale} onchange={(e) => setLocale(e.currentTarget.value as Locale)}>
  {#each LOCALES as l (l.code)}<option value={l.code}>{l.label}</option>{/each}
</select>

<style>
  .lang { padding: 5px 24px 5px 8px; border-radius: var(--r-sm); border: 1px solid transparent; background-color: transparent; color: var(--ink-2); font-size: 13.5px; font-weight: 500; cursor: pointer; transition: background var(--dur); }
  .lang:hover { background-color: var(--wash); color: var(--ink); }
  @media (max-width: 640px) { .lang { padding-right: 20px; max-width: 92px; } }
</style>
