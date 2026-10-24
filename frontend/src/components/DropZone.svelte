<script lang="ts">
  import { fileAccepted } from '../lib/file-accept';
  import { t, tn } from '../lib/i18n/index.svelte';

  let {
    accept = '.pdf,application/pdf',
    onFiles,
  }: {
    accept?: string;
    onFiles: (files: File[]) => void;
  } = $props();

  let dragging = $state(false);
  let rejected = $state(0);
  let input: HTMLInputElement;

  // Single entry point for drops and picker picks: both go through the
  // same accept filter so neither can forward a rejected file type.
  function forward(incoming: File[]): void {
    const allowed = incoming.filter((file) => fileAccepted(file, accept));
    rejected = incoming.length - allowed.length;
    if (allowed.length) onFiles(allowed);
  }

  function handleDrop(event: DragEvent): void {
    event.preventDefault();
    dragging = false;
    const files = event.dataTransfer?.files;
    if (files?.length) forward(Array.from(files));
  }

  function handleDragOver(event: DragEvent): void {
    event.preventDefault();
    dragging = true;
  }

  function handleDragLeave(): void {
    dragging = false;
  }

  function handleInputChange(event: Event): void {
    const target = event.currentTarget as HTMLInputElement;
    if (target.files?.length) forward(Array.from(target.files));
    target.value = '';
  }

  function openPicker(): void {
    input.click();
  }
</script>

<!-- The file input is a sibling, not a child: its click event would
     bubble back into the zone and re-trigger the picker. -->
<div
  role="button"
  tabindex="0"
  class="dropzone"
  class:dragging
  onclick={openPicker}
  onkeydown={(event) => {
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      openPicker();
    }
  }}
  ondrop={handleDrop}
  ondragover={handleDragOver}
  ondragleave={handleDragLeave}
  aria-label={t('common.dropHere')}
>
  <p class="drop-title">{t('common.dropHere')}</p>
  <p class="muted">{t('common.dropHint')}</p>
  {#if rejected > 0}
    <p class="rejected" role="status">{tn('common.rejectedFiles', rejected)}</p>
  {/if}
</div>
<input type="file" {accept} multiple hidden bind:this={input} onchange={handleInputChange} />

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
