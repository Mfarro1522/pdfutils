<script lang="ts">
  import ActionBar from '../../components/ActionBar.svelte';
  import DropZone from '../../components/DropZone.svelte';
  import FileList from '../../components/FileList.svelte';
  import type { PickedFile } from '../../lib/filesvc.svelte';
  import { t } from '../../lib/i18n/index.svelte';
  import { runTool, type ToolResult } from '../../lib/run';
  import { toolActionKey, toolSuffixKey } from '../catalog';

  let {
    run,
    busy = false,
  }: {
    run: (fn: () => Promise<ToolResult>) => Promise<void>;
    busy?: boolean;
  } = $props();

  let files = $state<PickedFile[]>([]);
  let lang = $state('spa');

  async function action(): Promise<void> {
    await run(() =>
      runTool(
        'ocr',
        files.map((f) => f.path),
        t(toolSuffixKey('ocr')),
        { lang },
      ),
    );
  }
</script>

<main class="tool">
  <DropZone
    accept=".png,.jpg,.jpeg,.tif,.tiff,image/png,image/jpeg,image/tiff"
    multiple
    onFiles={(incoming) => (files = [...files, ...incoming])}
  />
  {#if files.length}
    <FileList
      {files}
      onremove={(index) => (files = files.filter((_, i) => i !== index))}
      onclear={() => (files = [])}
    />
  {/if}
  <section class="panel options">
    <div class="field">
      <label for="ocr-lang">{t('tools.ocr.langLabel')}</label>
      <select id="ocr-lang" class="input" bind:value={lang}>
        <option value="spa">Español</option>
        <option value="eng">English</option>
      </select>
    </div>
    <p class="muted">{t('tools.ocr.imagesOnly')}</p>
  </section>
  <ActionBar {busy}>
    <button class="btn-primary" onclick={action} disabled={busy || files.length === 0}>
      {t(toolActionKey('ocr'))}
    </button>
  </ActionBar>
</main>
