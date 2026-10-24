<script lang="ts">
  import { i18n, setLocale, t } from '../lib/i18n/index.svelte';
  import { localeNames } from '../lib/i18n/messages';
  import { goHome } from '../lib/router.svelte';
  import { cycleTheme, theme } from '../lib/theme.svelte';

  let { title = '', back = false }: { title?: string; back?: boolean } = $props();

  const themeLabelKey = $derived(
    theme.value === 'auto'
      ? ('common.themeAuto' as const)
      : theme.value === 'light'
        ? ('common.themeLight' as const)
        : ('common.themeDark' as const),
  );
  const nextLocale = $derived(i18n.locale === 'es' ? 'en' : 'es');

  function toggleLanguage(): void {
    setLocale(nextLocale);
  }
</script>

<header class="header">
  {#if back}
    <button class="back" onclick={goHome}>{t('common.back')}</button>
  {/if}
  {#if title}
    <h1 class="title">{title}</h1>
  {/if}
  <div class="spacer"></div>
  <button
    class="chip"
    onclick={cycleTheme}
    aria-label={t('common.toggleTheme')}
    title={t('common.toggleTheme')}
  >
    {t(themeLabelKey)}
  </button>
  <button
    class="chip"
    onclick={toggleLanguage}
    aria-label={t('common.toggleLanguage')}
    title={t('common.toggleLanguage')}
  >
    {localeNames[nextLocale]}
  </button>
</header>

<style>
  .header {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-5);
  }

  .back {
    color: var(--color-primary);
    font-size: var(--text-sm);
  }

  .title {
    font-size: var(--text-lg);
  }

  .spacer {
    flex: 1;
  }

  .chip {
    font-size: var(--text-sm);
    color: var(--color-text-muted);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-sm);
    padding: var(--space-1) var(--space-2);
    transition:
      color var(--duration-fast) var(--ease),
      border-color var(--duration-fast) var(--ease);
  }

  .chip:hover {
    color: var(--color-text);
    border-color: var(--color-text-muted);
  }
</style>
