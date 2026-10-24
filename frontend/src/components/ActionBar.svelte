<script lang="ts">
  import { t } from '../lib/i18n/index.svelte';
  import type { Snippet } from 'svelte';

  let { busy = false, children }: { busy?: boolean; children?: Snippet } = $props();
</script>

<footer class="actionbar">
  {#if busy}
    <span class="busy" role="status">
      <span class="spinner" aria-hidden="true"></span>
      {t('common.busy')}
    </span>
  {/if}
  {@render children?.()}
</footer>

<style>
  .actionbar {
    position: sticky;
    bottom: 0;
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: var(--space-4);
    padding: var(--space-3) var(--space-5);
  }

  .busy {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    color: var(--color-text-muted);
    font-size: var(--text-sm);
  }

  .spinner {
    width: 1em;
    height: 1em;
    border: 2px solid var(--color-border);
    border-top-color: var(--color-primary);
    border-radius: 50%;
    animation: spin var(--duration-fast) linear infinite;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
