<script lang="ts">
  import ActionBar from '../../components/ActionBar.svelte';
  import DropZone from '../../components/DropZone.svelte';
  import FileList from '../../components/FileList.svelte';
  import { codedError } from '../../lib/errors';
  import type { PickedFile } from '../../lib/filesvc.svelte';
  import { t } from '../../lib/i18n/index.svelte';
  import { openPdf, renderPageToBlob } from '../../lib/pdfjs';
  import { discardImages, runTool, saveImage, type ToolResult } from '../../lib/run';
  import { toolAccept, toolActionKey, toolSuffixKey } from '../catalog';

  let {
    run,
    busy = false,
  }: {
    run: (fn: (signal: AbortSignal) => Promise<ToolResult>) => Promise<void>;
    busy?: boolean;
  } = $props();

  let direction = $state<'toPdf' | 'toImages'>('toPdf');
  let files = $state<PickedFile[]>([]);
  let format = $state<'png' | 'jpg'>('png');
  let quality = $state<'normal' | 'high'>('normal');
  let savedPages = $state(0);
  let totalPages = $state(0);

  const progress = $derived(totalPages > 0 ? `${savedPages}/${totalPages}` : '');
  const dropSpec = $derived(toolAccept('images', direction));

  function setDirection(next: 'toPdf' | 'toImages'): void {
    if (direction === next) return;
    direction = next;
    files = [];
  }

  async function pdfToImages(pdf: PickedFile, signal?: AbortSignal): Promise<ToolResult> {
    const suffix = t(toolSuffixKey('images'));
    const scale = quality === 'high' ? 2 : 1.25;
    const type = format === 'jpg' ? 'image/jpeg' : 'image/png';
    if (signal?.aborted) throw codedError('cancelled', 'cancelled');
    const opened = await openPdf(await pdf.read());
    const outputs: string[] = [];
    try {
      totalPages = opened.numPages;
      savedPages = 0;
      // One page at a time: bounded memory, and each page is saved as
      // soon as it is rendered.
      for (let page = 1; page <= opened.numPages; page++) {
        if (signal?.aborted) throw codedError('cancelled', 'cancelled');
        const blob = await renderPageToBlob(opened.doc, page, scale, type);
        if (signal?.aborted) throw codedError('cancelled', 'cancelled');
        const bytes = new Uint8Array(await blob.arrayBuffer());
        const res = await saveImage(pdf.path, suffix, format, page, bytes);
        outputs.push(...res.Outputs);
        savedPages = page;
        if (signal?.aborted) throw codedError('cancelled', 'cancelled');
      }
      return { Outputs: outputs };
    } catch (err) {
      if (outputs.length > 0) {
        try {
          await discardImages(outputs);
        } catch {
          // Keep the original error even if cleanup fails.
        }
      }
      throw err;
    } finally {
      await opened.destroy();
      savedPages = 0;
      totalPages = 0;
    }
  }

  async function action(): Promise<void> {
    if (direction === 'toPdf') {
      await run(() =>
        runTool(
          'images',
          files.map((f) => f.path),
          t(toolSuffixKey('images')),
          {},
        ),
      );
      return;
    }
    const pdf = files[0]!;
    await run((signal) => pdfToImages(pdf, signal));
  }
</script>

<main class="tool">
  <section class="panel options">
    <div class="field">
      <span class="label">{t('tools.images.directionLabel')}</span>
      <div class="radio-row">
        <label>
          <input
            type="radio"
            name="img-direction"
            value="toPdf"
            checked={direction === 'toPdf'}
            onchange={() => setDirection('toPdf')}
          />
          {t('tools.images.toPdf')}
        </label>
        <label>
          <input
            type="radio"
            name="img-direction"
            value="toImages"
            checked={direction === 'toImages'}
            onchange={() => setDirection('toImages')}
          />
          {t('tools.images.toImages')}
        </label>
      </div>
    </div>
    {#if direction === 'toImages'}
      <div class="field">
        <label for="img-format">{t('tools.images.formatLabel')}</label>
        <select id="img-format" class="input" bind:value={format}>
          <option value="png">PNG</option>
          <option value="jpg">JPG</option>
        </select>
      </div>
      <div class="field">
        <label for="img-quality">{t('tools.images.qualityLabel')}</label>
        <select id="img-quality" class="input" bind:value={quality}>
          <option value="normal">{t('tools.images.normal')}</option>
          <option value="high">{t('tools.images.high')}</option>
        </select>
      </div>
    {/if}
  </section>

  <DropZone
    compact={files.length > 0}
    accept={dropSpec.accept}
    multiple={dropSpec.multiple}
    onFiles={(incoming) =>
      (files = direction === 'toPdf' ? [...files, ...incoming] : [incoming[0]!])}
  />
  {#if files.length}
    <FileList
      {files}
      onremove={(index) => (files = files.filter((_, i) => i !== index))}
      onclear={() => (files = [])}
    />
  {/if}
  <ActionBar {busy}>
    <button
      class="btn-primary"
      onclick={action}
      disabled={busy || files.length === 0}
      data-progress={progress}
    >
      {t(toolActionKey('images'))}{progress ? ` (${progress})` : ''}
    </button>
  </ActionBar>
</main>
