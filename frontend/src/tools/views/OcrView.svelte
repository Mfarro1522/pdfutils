<script lang="ts">
  import { onMount } from 'svelte';
  import ActionBar from '../../components/ActionBar.svelte';
  import DropZone from '../../components/DropZone.svelte';
  import FileList from '../../components/FileList.svelte';
  import type { PickedFile } from '../../lib/filesvc.svelte';
  import { i18n, t } from '../../lib/i18n/index.svelte';
  import {
    defaultLanguage,
    isPdfSelection,
    languageLabel,
    mergeOcrSelection,
    wantedLanguage,
  } from '../../lib/ocrinput';
  import { ocrPdf } from '../../lib/pdfconvert';
  import { ocrLanguages, runTool, type ToolResult } from '../../lib/run';
  import { toolAccept, toolActionKey, toolSuffixKey } from '../catalog';

  let {
    run,
    busy = false,
  }: {
    run: (fn: (signal: AbortSignal) => Promise<ToolResult>) => Promise<void>;
    busy?: boolean;
  } = $props();

  const dropSpec = toolAccept('ocr');
  let files = $state<PickedFile[]>([]);
  let langs = $state<string[]>([]);
  let lang = $state('');
  let done = $state(0);
  let total = $state(0);

  const progress = $derived(total > 0 ? `${done}/${total}` : '');
  const missingWanted = $derived(!langs.includes(wantedLanguage(i18n.locale)));

  onMount(async () => {
    try {
      langs = await ocrLanguages();
      lang = defaultLanguage(langs, i18n.locale);
    } catch {
      // Tesseract failed to answer: the hint below tells what to install.
    }
  });

  async function action(): Promise<void> {
    const suffix = t(toolSuffixKey('ocr'));
    if (isPdfSelection(files)) {
      const pdf = files[0]!;
      await run(async (signal) => {
        try {
          return await ocrPdf(
            pdf,
            lang,
            suffix,
            (d, n) => {
              done = d;
              total = n;
            },
            signal,
          );
        } finally {
          done = 0;
          total = 0;
        }
      });
      return;
    }
    await run(() =>
      runTool(
        'ocr',
        files.map((f) => f.path),
        suffix,
        { lang },
      ),
    );
  }
</script>

<main class="tool">
  <DropZone
    compact={files.length > 0}
    {...dropSpec}
    onFiles={(incoming) => (files = mergeOcrSelection(files, incoming))}
  />
  {#if files.length}
    <FileList
      {files}
      onremove={(index) => (files = files.filter((_, i) => i !== index))}
      onclear={() => (files = [])}
    />
  {/if}
  <section class="panel options">
    {#if langs.length}
      <div class="field">
        <label for="ocr-lang">{t('tools.ocr.langLabel')}</label>
        <select id="ocr-lang" class="input" bind:value={lang}>
          {#each langs as code (code)}
            <option value={code}>{languageLabel(code)}</option>
          {/each}
        </select>
      </div>
    {/if}
    <p class="muted">{t('tools.ocr.accepts')}</p>
    {#if missingWanted}
      <p class="muted">{t('tools.ocr.installLanguage')}</p>
    {/if}
  </section>
  <ActionBar {busy}>
    <button class="btn-primary" onclick={action} disabled={busy || files.length === 0 || !lang}>
      {t(toolActionKey('ocr'))}{progress ? ` (${progress})` : ''}
    </button>
  </ActionBar>
</main>
