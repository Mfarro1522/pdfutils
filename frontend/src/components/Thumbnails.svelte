<script lang="ts">
  import { openPdf, type LoadedPdf } from '../lib/pdfjs';
  import type { PickedFile } from '../lib/filesvc.svelte';
  import { t } from '../lib/i18n/index.svelte';
  import Icon from './Icon.svelte';
  import ThumbPage from './ThumbPage.svelte';

  let {
    file,
    order,
    onreorder,
    onremove,
    onload,
  }: {
    file: PickedFile;
    /** Page numbers in display order (1-based). */
    order: number[];
    onreorder: (from: number, to: number) => void;
    onremove: (index: number) => void;
    /** Reports the page count once the document is open. */
    onload?: (pageCount: number) => void;
  } = $props();

  let loaded = $state<LoadedPdf | null>(null);
  let loadError = $state('');
  let dragIndex = $state(-1);
  let overIndex = $state(-1);

  // Depends on `file` only: reading `loaded` here would make every
  // finished load restart this effect, reopening the document forever.
  $effect(() => {
    const source = file;
    let cancelled = false;
    let opened: LoadedPdf | null = null;
    loadError = '';
    loaded = null;
    void (async () => {
      try {
        const doc = await openPdf(await source.read());
        if (cancelled) {
          // The component moved on before the load finished.
          await doc.destroy();
          return;
        }
        opened = doc;
        loaded = doc;
        onload?.(doc.numPages);
      } catch (err) {
        if (!cancelled) loadError = String(err);
      }
    })();
    return () => {
      cancelled = true;
      // Release the document: pdf.js keeps workers and memory alive
      // until the loading task is destroyed.
      void opened?.destroy();
    };
  });

  function dropOn(target: number): void {
    if (dragIndex >= 0 && dragIndex !== target) onreorder(dragIndex, target);
    dragIndex = -1;
    overIndex = -1;
  }
</script>

{#if loadError}
  <p class="muted">{loadError}</p>
{:else if !loaded}
  <p class="muted">{t('common.busy')}</p>
{:else}
  <p class="muted">{t('tools.organize.hint')}</p>
  <div class="grid">
    {#each order as page, index (page)}
      <figure
        class:dragging={dragIndex === index}
        class:over={overIndex === index && dragIndex !== index}
        draggable="true"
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
        <button
          class="remove"
          onclick={() => onremove(index)}
          aria-label="{t('common.removeFile')}: {t('common.page')} {page}"
          title={t('common.removeFile')}
        >
          <Icon name="x" size={14} />
        </button>
        <ThumbPage doc={loaded.doc} {page} />
        <figcaption>{page}</figcaption>
      </figure>
    {/each}
  </div>
{/if}

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(8.5rem, 1fr));
    gap: var(--space-4);
    padding: var(--space-4);
    background: var(--color-sunken);
    border-radius: var(--radius-lg);
  }

  figure {
    position: relative;
    margin: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-2);
    cursor: grab;
    transition:
      transform var(--duration-fast) var(--ease),
      opacity var(--duration-fast) var(--ease);
  }

  figure:hover {
    transform: translateY(-2px);
  }

  figure.dragging {
    opacity: 0.4;
  }

  figure.over :global(.thumb) {
    outline: 2px solid var(--color-primary);
    outline-offset: 2px;
  }

  figcaption {
    font-size: var(--text-xs);
    font-weight: 600;
    color: var(--color-text-muted);
    font-variant-numeric: tabular-nums;
  }

  /* Always visible: the hint above tells people to look for it. */
  .remove {
    position: absolute;
    top: var(--space-1);
    right: var(--space-1);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: var(--space-5);
    height: var(--space-5);
    border-radius: var(--radius-full);
    color: var(--color-text-muted);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    box-shadow: var(--shadow-sm);
    transition:
      background-color var(--duration-fast) var(--ease),
      color var(--duration-fast) var(--ease);
  }

  .remove:hover {
    color: var(--color-on-danger);
    background: var(--color-danger);
    border-color: var(--color-danger);
  }
</style>
