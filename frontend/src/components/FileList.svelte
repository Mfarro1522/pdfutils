<script lang="ts">
  import type { PickedFile } from '../lib/filesvc.svelte';
  import { t, tn } from '../lib/i18n/index.svelte';

  let {
    files,
    reorderable = false,
    onremove,
    onreorder,
    onclear,
  }: {
    files: PickedFile[];
    reorderable?: boolean;
    onremove: (index: number) => void;
    onreorder?: (from: number, to: number) => void;
    onclear?: () => void;
  } = $props();

  let dragIndex = $state(-1);

  function dropOn(target: number): void {
    if (dragIndex >= 0 && dragIndex !== target && onreorder) {
      onreorder(dragIndex, target);
    }
    dragIndex = -1;
  }
</script>

<section class="panel">
  <div class="head">
    <span class="muted">{tn('common.selectedFiles', files.length)}</span>
    {#if onclear && files.length}
      <span class="spacer"></span>
      <button class="link-btn" onclick={onclear}>{t('common.clear')}</button>
    {/if}
  </div>
  {#if reorderable}
    <p class="muted">{t('common.dragToReorder')}</p>
  {/if}
  <ul>
    {#each files as file, index (file.path)}
      <li
        draggable={reorderable}
        ondragstart={() => (dragIndex = index)}
        ondragover={(event) => event.preventDefault()}
        ondrop={() => dropOn(index)}
      >
        <span class="name">{file.name}</span>
        <span class="actions">
          {#if reorderable}
            <button
              class="link-btn"
              onclick={() => onreorder?.(index, index - 1)}
              disabled={index === 0}
              aria-label={t('common.moveUp')}
            >
              ↑
            </button>
            <button
              class="link-btn"
              onclick={() => onreorder?.(index, index + 1)}
              disabled={index === files.length - 1}
              aria-label={t('common.moveDown')}
            >
              ↓
            </button>
          {/if}
          <button
            class="link-btn"
            onclick={() => onremove(index)}
            aria-label="{t('common.removeFile')}: {file.name}"
          >
            {t('common.removeFile')}
          </button>
        </span>
      </li>
    {/each}
  </ul>
</section>

<style>
  .panel {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .head {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }

  .spacer {
    flex: 1;
  }

  li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    padding: var(--space-2) 0;
    border-bottom: 1px solid var(--color-border);
  }

  li:last-child {
    border-bottom: none;
  }

  li[draggable='true'] {
    cursor: grab;
  }

  .name {
    overflow-wrap: anywhere;
  }

  .actions {
    display: flex;
    gap: var(--space-2);
    white-space: nowrap;
  }
</style>
