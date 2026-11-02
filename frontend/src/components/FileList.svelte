<script lang="ts">
  import type { PickedFile } from '../lib/filesvc.svelte';
  import { t, tn } from '../lib/i18n/index.svelte';
  import Icon from './Icon.svelte';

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
  let overIndex = $state(-1);

  function dropOn(target: number): void {
    if (dragIndex >= 0 && dragIndex !== target && onreorder) {
      onreorder(dragIndex, target);
    }
    dragIndex = -1;
    overIndex = -1;
  }
</script>

<section class="list">
  <div class="head">
    <span class="count">{tn('common.selectedFiles', files.length)}</span>
    {#if reorderable && files.length > 1}
      <span class="muted">{t('common.dragToReorder')}</span>
    {/if}
    {#if onclear && files.length}
      <span class="spacer"></span>
      <button class="link-btn" onclick={onclear}>{t('common.clear')}</button>
    {/if}
  </div>
  <ul>
    {#each files as file, index (file.path)}
      <li
        class:dragging={dragIndex === index}
        class:over={overIndex === index && dragIndex !== index}
        draggable={reorderable}
        ondragstart={() => (dragIndex = index)}
        ondragover={(event) => {
          event.preventDefault();
          overIndex = index;
        }}
        ondragend={() => {
          dragIndex = -1;
          overIndex = -1;
        }}
        ondrop={() => dropOn(index)}
      >
        {#if reorderable}
          <span class="grip"><Icon name="grip" size={16} /></span>
        {/if}
        <span class="file-icon"><Icon name="file" size={18} /></span>
        <span class="name">{file.name}</span>
        <span class="actions">
          {#if reorderable}
            <button
              class="btn-icon"
              onclick={() => onreorder?.(index, index - 1)}
              disabled={index === 0}
              aria-label={t('common.moveUp')}
              title={t('common.moveUp')}
            >
              <Icon name="arrowUp" size={16} />
            </button>
            <button
              class="btn-icon"
              onclick={() => onreorder?.(index, index + 1)}
              disabled={index === files.length - 1}
              aria-label={t('common.moveDown')}
              title={t('common.moveDown')}
            >
              <Icon name="arrowDown" size={16} />
            </button>
          {/if}
          <button
            class="btn-icon"
            onclick={() => onremove(index)}
            aria-label="{t('common.removeFile')}: {file.name}"
            title={t('common.removeFile')}
          >
            <Icon name="x" size={16} />
          </button>
        </span>
      </li>
    {/each}
  </ul>
</section>

<style>
  .list {
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-sm);
    overflow: hidden;
  }

  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-1) var(--space-3);
    padding: var(--space-3) var(--space-4);
    border-bottom: 1px solid var(--color-border);
  }

  .count {
    font-size: var(--text-sm);
    font-weight: 600;
  }

  .spacer {
    flex: 1;
  }

  li {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-2) var(--space-2) var(--space-3);
    border-bottom: 1px solid var(--color-border);
    transition: background-color var(--duration-fast) var(--ease);
  }

  li:last-child {
    border-bottom: none;
  }

  li:hover {
    background: var(--color-bg);
  }

  li.dragging {
    opacity: 0.45;
  }

  li.over {
    background: var(--color-primary-soft);
  }

  li[draggable='true'] {
    cursor: grab;
  }

  .grip,
  .file-icon {
    display: inline-flex;
    flex: none;
    color: var(--color-text-muted);
  }

  .name {
    flex: 1;
    min-width: 0;
    font-size: var(--text-sm);
    overflow-wrap: anywhere;
  }

  .actions {
    display: flex;
    flex: none;
    gap: var(--space-1);
  }
</style>
