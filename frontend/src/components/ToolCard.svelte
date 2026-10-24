<script lang="ts">
  import { t } from '../lib/i18n/index.svelte';
  import { navigate } from '../lib/router.svelte';
  import { toolDescKey, toolNameKey, type ToolDef } from '../tools/catalog';
  import Icon from './Icon.svelte';

  let { tool, available }: { tool: ToolDef; available: boolean } = $props();

  function open(): void {
    if (available) navigate(`/tool/${tool.id}`);
  }
</script>

<button class="card" class:unavailable={!available} onclick={open} disabled={!available}>
  <span class="icon"><Icon name={tool.icon} /></span>
  <span class="name">{t(toolNameKey(tool.id))}</span>
  <span class="desc">{t(toolDescKey(tool.id))}</span>
  {#if !available}
    <span class="badge">{t('common.comingSoon')}</span>
  {/if}
</button>

<style>
  .card {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-2);
    text-align: left;
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-md);
    padding: var(--space-4);
    box-shadow: var(--shadow-sm);
    transition:
      box-shadow var(--duration-fast) var(--ease),
      border-color var(--duration-fast) var(--ease);
  }

  .card:hover:not(:disabled) {
    box-shadow: var(--shadow-md);
    border-color: var(--color-primary);
  }

  .card.unavailable {
    opacity: 0.55;
  }

  .icon {
    display: inline-flex;
    color: var(--color-primary);
  }

  .name {
    font-weight: 600;
  }

  .desc {
    color: var(--color-text-muted);
    font-size: var(--text-sm);
  }

  .badge {
    position: absolute;
    top: var(--space-3);
    right: var(--space-3);
    font-size: var(--text-sm);
    color: var(--color-text-muted);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-sm);
    padding: var(--space-1) var(--space-2);
  }
</style>
