<script lang="ts">
  import ActionBar from '../../components/ActionBar.svelte';
  import DropZone from '../../components/DropZone.svelte';
  import type { PickedFile } from '../../lib/filesvc.svelte';
  import { t } from '../../lib/i18n/index.svelte';
  import { runTool, type ToolResult } from '../../lib/run';
  import { toolActionKey, toolSuffixKey } from '../catalog';

  let {
    run,
    busy = false,
    gsAvailable = false,
  }: {
    run: (fn: () => Promise<ToolResult>) => Promise<void>;
    busy?: boolean;
    gsAvailable?: boolean;
  } = $props();

  let file = $state<PickedFile | null>(null);
  let engine = $state<'pdfcpu' | 'gs'>('pdfcpu');

  async function action(): Promise<void> {
    if (!file) return;
    await run(() => runTool('compress', [file!.path], t(toolSuffixKey('compress')), { engine }));
  }
</script>

<main class="tool">
  {#if file}
    <p class="filename">{file.name}</p>
  {:else}
    <DropZone
      accept=".pdf,application/pdf"
      multiple={false}
      onFiles={(f) => (file = f[0] ?? null)}
    />
  {/if}
  {#if file}
    <section class="panel options">
      <div class="field">
        <label for="compress-engine">{t('tools.compress.engineLabel')}</label>
        <select id="compress-engine" class="input" bind:value={engine}>
          <option value="pdfcpu">{t('tools.compress.engineStandard')}</option>
          {#if gsAvailable}
            <option value="gs">{t('tools.compress.engineGs')}</option>
          {/if}
        </select>
        {#if !gsAvailable}
          <p class="muted">{t('tools.compress.gsMissing')}</p>
        {/if}
      </div>
      <button class="link-btn" onclick={() => (file = null)}>{t('common.removeFile')}</button>
    </section>
  {/if}
  <ActionBar {busy}>
    <button class="btn-primary" onclick={action} disabled={busy || !file}>
      {t(toolActionKey('compress'))}
    </button>
  </ActionBar>
</main>
