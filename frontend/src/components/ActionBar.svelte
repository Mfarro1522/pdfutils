<script lang="ts">
  import { getContext, type Snippet } from 'svelte';
  import { t } from '../lib/i18n/index.svelte';

  let {
    busy = false,
    oncancel,
    children,
  }: {
    busy?: boolean;
    oncancel?: () => void;
    children?: Snippet;
  } = $props();

  const ctxCancel = getContext<(() => void) | undefined>('tool-cancel');

  function handleCancel(): void {
    (oncancel ?? ctxCancel)?.();
  }
</script>

<footer class="actionbar">
  {#if busy}
    <span class="busy" role="status">
      <span class="spinner" aria-hidden="true"></span>
      {t('common.busy')}
    </span>
    <button type="button" class="btn-secondary" onclick={handleCancel}>
      {t('common.cancel')}
    </button>
  {/if}
  {@render children?.()}
</footer>

<style>
  /* Rests at the bottom of the window; content fades out beneath it. */
  .actionbar {
    position: sticky;
    bottom: 0;
    margin-top: auto;
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: var(--space-4);
    padding: var(--space-5) 0 var(--space-4);
    background: var(--actionbar-bg);
    pointer-events: none;
  }

  .actionbar :global(*) {
    pointer-events: auto;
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
    border-radius: var(--radius-full);
    animation: spin var(--duration-spin) linear infinite;
  }

  /* The global reduced-motion rule would turn this into a strobe. */
  @media (prefers-reduced-motion: reduce) {
    .spinner {
      animation: none !important;
      border-top-color: var(--color-border-strong);
    }
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
