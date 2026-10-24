<script lang="ts">
  import { fileAccepted } from '../lib/file-accept';
  import { inWails, onFilesDropped, pickFiles, type PickedFile } from '../lib/filesvc.svelte';
  import { t, tn } from '../lib/i18n/index.svelte';

  let {
    accept = '.pdf,application/pdf',
    multiple = true,
    onFiles,
  }: {
    accept?: string;
    multiple?: boolean;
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
  <p class="drop-title">{t('common.dropHere')}</p>
  <p class="muted">{t('common.dropHint')}</p>
  {#if rejected > 0}
    <p class="rejected" role="status">{tn('common.rejectedFiles', rejected)}</p>
  {/if}
</div>

<style>
  .dropzone {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    padding: var(--space-8) var(--space-5);
    background: var(--color-surface);
    border: 2px dashed var(--color-border);
    border-radius: var(--radius-md);
    color: var(--color-text-muted);
    cursor: pointer;
    transition:
      border-color var(--duration-fast) var(--ease),
      color var(--duration-fast) var(--ease);
  }

  .dropzone:hover,
  .dropzone.dragging {
    border-color: var(--color-primary);
    color: var(--color-text);
  }

  .drop-title {
    font-size: var(--text-lg);
    color: var(--color-text);
  }

  .rejected {
    color: var(--color-danger);
    font-size: var(--text-sm);
  }
</style>
