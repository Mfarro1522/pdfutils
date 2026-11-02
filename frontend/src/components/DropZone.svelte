<script lang="ts">
  import { fileAccepted } from '../lib/file-accept';
  import { inWails, onFilesDropped, pickFiles, type PickedFile } from '../lib/filesvc.svelte';
  import { t, tn } from '../lib/i18n/index.svelte';
  import Icon from './Icon.svelte';

  let {
    accept = '.pdf,application/pdf',
    multiple = true,
    compact = false,
    onFiles,
  }: {
    accept?: string;
    multiple?: boolean;
    /** Slim layout for when files are already selected. */
    compact?: boolean;
    onFiles: (files: PickedFile[]) => void;
  } = $props();

  let dragging = $state(false);
  let rejected = $state(0);

  // Single entry point for drops and picker picks: both go through the
  // same accept filter so neither can forward a rejected file type.
  function forward(incoming: PickedFile[]): void {
    const allowed = incoming.filter((file) => fileAccepted(file.name, '', accept));
    rejected = incoming.length - allowed.length;
    if (allowed.length) onFiles(allowed);
  }

  async function browse(): Promise<void> {
    try {
      forward(await pickFiles(accept, multiple));
    } catch {
      // Dialog cancelled or unavailable: nothing to do.
    }
  }

  function handleDrop(event: DragEvent): void {
    event.preventDefault();
    dragging = false;
    // In Wails the native drop (with real paths) arrives via onFilesDropped;
    // forwarding these browser File objects too would add every file twice.
    if (inWails()) return;
    const files = Array.from(event.dataTransfer?.files ?? []);
    if (files.length) {
      forward(
        files.map((file) => ({
          path: file.name,
          name: file.name,
          size: file.size,
          read: async () => new Uint8Array(await file.arrayBuffer()),
        })),
      );
    }
  }

  function handleDragOver(event: DragEvent): void {
    event.preventDefault();
    dragging = true;
  }

  // In Wails the native drop target drives the drops; in the browser
  // the classic drag events on this element do.
  $effect(() => {
    if (!inWails()) return;
    return onFilesDropped((files) => forward(files));
  });
</script>

<div
  role="button"
  tabindex="0"
  class="dropzone"
  class:dragging
  class:compact
  style="--wails-drop-target: drop"
  onclick={browse}
  onkeydown={(event) => {
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      void browse();
    }
  }}
  ondrop={handleDrop}
  ondragover={handleDragOver}
  ondragleave={() => (dragging = false)}
  aria-label={t('common.dropHere')}
>
  <span class="tile"><Icon name="upload" size={compact ? 18 : 26} /></span>
  <div class="text">
    <p class="drop-title">{t('common.dropHere')}</p>
    <p class="muted">{t('common.dropHint')}</p>
    {#if rejected > 0}
      <p class="rejected" role="status">{tn('common.rejectedFiles', rejected)}</p>
    {/if}
  </div>
</div>

<style>
  .dropzone {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--space-4);
    flex: 1;
    min-height: 16rem;
    max-height: 30rem;
    padding: var(--space-6) var(--space-5);
    text-align: center;
    background: var(--color-surface);
    border: 2px dashed var(--color-border-strong);
    border-radius: var(--radius-lg);
    cursor: pointer;
    transition:
      border-color var(--duration-fast) var(--ease),
      background-color var(--duration-fast) var(--ease);
  }

  .dropzone:hover,
  .dropzone.dragging {
    border-color: var(--color-primary);
    background: var(--color-primary-soft);
  }

  .dropzone.compact {
    flex-direction: row;
    justify-content: flex-start;
    gap: var(--space-3);
    flex: none;
    min-height: 0;
    padding: var(--space-3) var(--space-4);
    text-align: left;
  }

  .tile {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
    width: var(--size-tile-lg);
    height: var(--size-tile-lg);
    border-radius: var(--radius-lg);
    color: var(--color-primary);
    background: var(--color-primary-soft);
    transition: transform var(--duration-base) var(--ease);
  }

  .dropzone:hover .tile,
  .dropzone.dragging .tile {
    background: var(--color-surface);
    transform: translateY(-2px);
  }

  .compact .tile {
    width: var(--size-tile-sm);
    height: var(--size-tile-sm);
    border-radius: var(--radius-sm);
  }

  .text {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  .drop-title {
    font-size: var(--text-lg);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
  }

  .compact .drop-title {
    font-size: var(--text-sm);
    letter-spacing: normal;
  }

  .compact .text {
    flex-direction: row;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 0 var(--space-2);
  }

  .rejected {
    color: var(--color-danger);
    font-size: var(--text-sm);
  }
</style>
