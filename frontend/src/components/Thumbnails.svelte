<script lang="ts">
  import { openPdf, type LoadedPdf } from '../lib/pdfjs';
  import type { PickedFile } from '../lib/filesvc.svelte';
  import { t } from '../lib/i18n/index.svelte';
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

  $effect(() => {
    let cancelled = false;
    loadError = '';
    const previous = loaded;
    loaded = null;
    void (async () => {
      try {
        const opened = await openPdf(await file.read());
        if (cancelled) {
          // The component moved on before the load finished.
          await opened.destroy();
          return;
        }
        loaded = opened;
        onload?.(opened.numPages);
      } catch (err) {
        if (!cancelled) loadError = String(err);
      }
    })();
    return () => {
      cancelled = true;
      // Release the previous document: pdf.js keeps workers and memory
      // alive until the loading task is destroyed.
      if (previous) {
        void previous.destroy();
      }
    };
  });

  function dropOn(target: number): void {
    if (dragIndex >= 0 && dragIndex !== target) onreorder(dragIndex, target);
    dragIndex = -1;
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
        draggable="true"
        ondragstart={() => (dragIndex = index)}
        ondragover={(event) => event.preventDefault()}
        ondrop={() => dropOn(index)}
      >
        <ThumbPage doc={loaded.doc} {page} />
        <figcaption>
          <span>{page}</span>
          <button
            class="remove"
            onclick={() => onremove(index)}
            aria-label="{t('common.removeFile')}: {page}"
          >
            ×
          </button>
        </figcaption>
      </figure>
    {/each}
  </div>
{/if}

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(8rem, 1fr));
    gap: var(--space-3);
  }

  figure {
    margin: 0;
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-sm);
    padding: var(--space-2);
    cursor: grab;
  }

  figcaption {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: var(--text-sm);
    color: var(--color-text-muted);
  }

  .remove {
    color: var(--color-danger);
    font-size: var(--text-base);
    line-height: 1;
    padding: 0 var(--space-1);
  }
</style>
