<script lang="ts">
  import { t } from '../lib/i18n/index.svelte';
  import Icon from './Icon.svelte';

  let { name, onremove }: { name: string; onremove: () => void } = $props();
</script>

<div class="file-card">
  <span class="tile"><Icon name="file" size={20} /></span>
  <span class="name">{name}</span>
  <button class="btn-ghost btn-sm" onclick={onremove} aria-label="{t('common.removeFile')}: {name}">
    <Icon name="x" size={16} />
    {t('common.removeFile')}
  </button>
</div>

<style>
  .file-card {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-lg);
    padding: var(--space-3);
    box-shadow: var(--shadow-sm);
  }

  .tile {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
    width: var(--size-tile-md);
    height: var(--size-tile-md);
    border-radius: var(--radius-md);
    color: var(--color-primary);
    background: var(--color-primary-soft);
  }

  .name {
    flex: 1;
    min-width: 0;
    font-size: var(--text-sm);
    font-weight: 600;
    overflow-wrap: anywhere;
  }
</style>
