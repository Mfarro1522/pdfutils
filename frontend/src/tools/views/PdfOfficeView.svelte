<script lang="ts">
  import ActionBar from '../../components/ActionBar.svelte';
  import DropZone from '../../components/DropZone.svelte';
  import FileList from '../../components/FileList.svelte';
  import type { PickedFile } from '../../lib/filesvc.svelte';
  import { t } from '../../lib/i18n/index.svelte';
  import type { OfficeFormat } from '../../lib/pageanalysis';
  import { pdfToOffice } from '../../lib/pdfconvert';
  import type { ToolResult } from '../../lib/run';
  import { toolAccept, toolActionKey, toolSuffixKey } from '../catalog';

  let {
    run,
    busy = false,
  }: {
    run: (fn: (signal: AbortSignal) => Promise<ToolResult>) => Promise<void>;
    busy?: boolean;
  } = $props();

  const dropSpec = toolAccept('pdfoffice');
  let files = $state<PickedFile[]>([]);
  let format = $state<OfficeFormat>('docx');
  let done = $state(0);
  let total = $state(0);

  const progress = $derived(total > 0 ? `${done}/${total}` : '');

  async function action(): Promise<void> {
    const pdf = files[0]!;
    await run(async (signal) => {
      try {
        return await pdfToOffice(
          pdf,
          format,
          t(toolSuffixKey('pdfoffice')),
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
  }
</script>

<main class="tool">
  <section class="panel options">
    <div class="field">
      <span class="label">{t('tools.pdfoffice.formatLabel')}</span>
      <div class="radio-row">
        <label>
          <input type="radio" name="office-format" value="docx" bind:group={format} />
          {t('tools.pdfoffice.word')}
        </label>
        <label>
          <input type="radio" name="office-format" value="pptx" bind:group={format} />
          {t('tools.pdfoffice.powerpoint')}
        </label>
      </div>
    </div>
    <p class="muted">
      {format === 'docx' ? t('tools.pdfoffice.wordHint') : t('tools.pdfoffice.powerpointHint')}
    </p>
  </section>

  <DropZone
    compact={files.length > 0}
    {...dropSpec}
    onFiles={(incoming) => (files = [incoming[0]!])}
  />
  {#if files.length}
    <FileList {files} onremove={() => (files = [])} onclear={() => (files = [])} />
  {/if}
  <ActionBar {busy}>
    <button class="btn-primary" onclick={action} disabled={busy || files.length === 0}>
      {t(toolActionKey('pdfoffice'))}{progress ? ` (${progress})` : ''}
    </button>
  </ActionBar>
</main>
