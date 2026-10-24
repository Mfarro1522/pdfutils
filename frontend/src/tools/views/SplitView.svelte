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
  }: {
    run: (fn: () => Promise<ToolResult>) => Promise<void>;
    busy?: boolean;
  } = $props();

  let file = $state<PickedFile | null>(null);
  let mode = $state<'ranges' | 'each'>('ranges');
  let ranges = $state('');

  const ready = $derived(Boolean(file) && (mode === 'each' || ranges.trim() !== ''));

  async function action(): Promise<void> {
    if (!file) return;
    await run(() =>
      runTool('split', [file!.path], t(toolSuffixKey('split')), {
        mode,
        ranges: ranges.trim(),
      }),
    );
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
        <span class="label">{t('tools.split.modeLabel')}</span>
        <div class="radio-row">
          <label
            ><input type="radio" name="split-mode" value="ranges" bind:group={mode} />
            {t('tools.split.ranges')}</label
          >
          <label
            ><input type="radio" name="split-mode" value="each" bind:group={mode} />
            {t('tools.split.each')}</label
          >
        </div>
      </div>
      {#if mode === 'ranges'}
        <div class="field">
          <label for="split-ranges">{t('tools.split.rangesLabel')}</label>
          <input
            id="split-ranges"
            class="input"
            bind:value={ranges}
            placeholder={t('tools.split.rangesPlaceholder')}
          />
        </div>
      {/if}
      <button class="link-btn" onclick={() => (file = null)}>{t('common.removeFile')}</button>
    </section>
  {/if}
  <ActionBar {busy}>
    <button class="btn-primary" onclick={action} disabled={busy || !ready}>
      {t(toolActionKey('split'))}
    </button>
  </ActionBar>
</main>
