<script lang="ts">
  import { renderPageToBlob, type PDFDocumentProxy } from '../lib/pdfjs';

  let { doc, page }: { doc: PDFDocumentProxy; page: number } = $props();

  let el = $state<HTMLElement | null>(null);
  let src = $state('');

  // Render only when the thumbnail scrolls into view; the wrapper keeps
  // a stable observed element across the placeholder→image swap, and
  // the blob URL is revoked when the thumbnail goes away.
  $effect(() => {
    if (!el) return;
    const observer = new IntersectionObserver((entries) => {
      if (!entries.some((entry) => entry.isIntersecting)) return;
      observer.disconnect();
      void renderPageToBlob(doc, page, 0.22, 'image/png')
        .then((blob) => {
          if (src) URL.revokeObjectURL(src);
          src = URL.createObjectURL(blob);
        })
        .catch(() => undefined);
    });
    observer.observe(el);
    return () => {
      observer.disconnect();
      if (src) URL.revokeObjectURL(src);
    };
  });
</script>

<div bind:this={el} class="thumb">
  {#if src}
    <img {src} alt="page {page}" />
  {:else}
    <div class="placeholder" role="img" aria-label="page {page}"></div>
  {/if}
</div>

<style>
  .thumb {
    width: 100%;
  }

  img,
  .placeholder {
    width: 100%;
    aspect-ratio: 210 / 297;
    object-fit: contain;
    border-radius: var(--radius-sm);
    background: var(--color-bg);
    display: block;
  }

  .placeholder {
    border: 1px dashed var(--color-border);
  }
</style>
