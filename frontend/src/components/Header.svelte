<script lang="ts">
  import { i18n, setLocale, t } from '../lib/i18n/index.svelte';
  import { localeNames } from '../lib/i18n/messages';
  import { goHome } from '../lib/router.svelte';
  import { cycleTheme, theme } from '../lib/theme.svelte';
  import { toolDescKey, toolNameKey, type ToolDef } from '../tools/catalog';
  import BrandMark from './BrandMark.svelte';
  import Icon from './Icon.svelte';
  import ToolIcon from './ToolIcon.svelte';

  let {
    tool,
    back = false,
    backDisabled = false,
  }: { tool?: ToolDef; back?: boolean; backDisabled?: boolean } = $props();

  const themeLooks = {
    auto: { label: 'common.themeAuto', icon: 'contrast' },
    light: { label: 'common.themeLight', icon: 'sun' },
    dark: { label: 'common.themeDark', icon: 'moon' },
    terminal: { label: 'common.themeTerminal', icon: 'terminal' },
    arcade: { label: 'common.themeArcade', icon: 'gamepad' },
    glass: { label: 'common.themeGlass', icon: 'glass' },
    paper: { label: 'common.themePaper', icon: 'paper' },
  } as const;
  const look = $derived(themeLooks[theme.value]);
  const nextLocale = $derived(i18n.locale === 'es' ? 'en' : 'es');

  function toggleLanguage(): void {
    setLocale(nextLocale);
  }
</script>

<header class="header">
  {#if back}
    <button class="btn-ghost btn-sm back" onclick={goHome} disabled={backDisabled}>
      <Icon name="arrowLeft" size={16} />
      {t('common.back')}
    </button>
    <span class="divider"></span>
  {:else}
    <span class="brand">
      <BrandMark />
      {t('app.name')}
    </span>
  {/if}
  {#if tool}
    <ToolIcon icon={tool.icon} category={tool.category} size="sm" />
    <div class="heading">
      <h1>{t(toolNameKey(tool.id))}</h1>
      <p class="desc">{t(toolDescKey(tool.id))}</p>
    </div>
  {/if}
  <div class="spacer"></div>
  <button
    class="btn-ghost btn-sm"
    onclick={cycleTheme}
    aria-label="{t('common.toggleTheme')}: {t(look.label)}"
    title={t('common.toggleTheme')}
  >
    <Icon name={look.icon} size={16} />
    {t(look.label)}
  </button>
  <button
    class="btn-ghost btn-sm"
    onclick={toggleLanguage}
    aria-label={t('common.toggleLanguage')}
    title={t('common.toggleLanguage')}
  >
    <Icon name="globe" size={16} />
    {localeNames[nextLocale]}
  </button>
</header>

<style>
  .header {
    position: sticky;
    top: 0;
    z-index: 10;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: var(--space-8);
    padding: var(--space-2) var(--space-5);
    background: var(--color-surface);
    border-bottom: 1px solid var(--color-border);
  }

  .brand {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--text-lg);
    font-weight: 700;
    letter-spacing: var(--tracking-tight);
  }

  .back {
    margin-left: calc(-1 * var(--space-2));
  }

  .divider {
    width: 1px;
    height: var(--space-5);
    background: var(--color-border);
  }

  .heading {
    min-width: 0;
  }

  h1 {
    font-size: var(--text-base);
    font-weight: 600;
    letter-spacing: normal;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .desc {
    font-size: var(--text-xs);
    color: var(--color-text-muted);
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .spacer {
    flex: 1;
  }
</style>
