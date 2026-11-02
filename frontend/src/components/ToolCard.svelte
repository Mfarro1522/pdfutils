<script lang="ts">
  import { t } from '../lib/i18n/index.svelte';
  import { navigate } from '../lib/router.svelte';
  import type { AvailabilityInfo } from '../lib/run';
  import { toolDescKey, toolNameKey, type ToolDef } from '../tools/catalog';
  import ToolIcon from './ToolIcon.svelte';

  let {
    tool,
    info = { available: false },
  }: {
    tool: ToolDef;
    info?: AvailabilityInfo;
  } = $props();

  // `missing` names a real dependency; without it the availability is
  // simply not known yet and the card must not flash as unavailable.
  const unavailable = $derived(!info.available && !!info.missing);
  const tooltip = $derived(unavailable ? `${t('common.requires')}: ${info.missing}` : '');

  function open(): void {
    if (info.available) navigate(`/tool/${tool.id}`);
  }
</script>

<button class="card" class:unavailable onclick={open} disabled={!info.available} title={tooltip}>
  <ToolIcon icon={tool.icon} category={tool.category} />
  <span class="name">{t(toolNameKey(tool.id))}</span>
  <span class="desc">{t(toolDescKey(tool.id))}</span>
  {#if unavailable}
    <span class="badge">{t('common.requires')} {info.missing}</span>
  {/if}
</button>

<style>
  .card {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-1);
    min-width: 0;
    text-align: left;
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-lg);
    padding: var(--space-4);
    box-shadow: var(--shadow-sm);
    transition:
      box-shadow var(--duration-fast) var(--ease),
      border-color var(--duration-fast) var(--ease),
      transform var(--duration-fast) var(--ease);
  }

  .card:hover:not(:disabled) {
    box-shadow: var(--shadow-md);
    border-color: var(--color-border-strong);
    transform: translateY(-2px);
  }

  .card:active:not(:disabled) {
    box-shadow: var(--shadow-sm);
    transform: none;
  }

  .card.unavailable {
    background: transparent;
    border-style: dashed;
    border-color: var(--color-border-strong);
    box-shadow: none;
  }

  .card.unavailable :global(.tile) {
    color: var(--color-text-muted);
    background: var(--color-sunken);
  }

  .name {
    margin-top: var(--space-2);
    font-size: var(--text-sm);
    font-weight: 600;
    line-height: 1.3;
  }

  .desc {
    color: var(--color-text-muted);
    font-size: var(--text-xs);
    line-height: 1.4;
  }

  .badge {
    margin-top: auto;
    padding-top: var(--space-2);
    font-size: var(--text-xs);
    font-weight: 600;
    color: var(--color-warning);
  }
</style>
