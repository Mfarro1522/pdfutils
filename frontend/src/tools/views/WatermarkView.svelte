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
  let text = $state('');
  let opacity = $state(0.15);
  let diagonal = $state(true);

  async function action(): Promise<void> {
    if (!file) return;
    await run(() =>
      runTool('watermark', [file!.path], t(toolSuffixKey('watermark')), {
        text: text.trim(),
        opacity,
        diagonal,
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
        <label for="wm-text">{t('tools.watermark.textLabel')}</label>
        <input
          id="wm-text"
          class="input"
          bind:value={text}
          placeholder={t('tools.watermark.textPlaceholder')}
        />
      </div>
      <div class="field">
        <label for="wm-opacity"
          >{t('tools.watermark.opacityLabel')}: {Math.round(opacity * 100)} %</label
        >
        <input id="wm-opacity" type="range" min="0.05" max="1" step="0.05" bind:value={opacity} />
      </div>
      <div class="field">
        <span class="label">{t('tools.watermark.styleLabel')}</span>
        <div class="radio-row">
          <label
            ><input type="radio" name="wm-style" value="true" bind:group={diagonal} />
            {t('tools.watermark.diagonal')}</label
          >
          <label
            ><input type="radio" name="wm-style" value="false" bind:group={diagonal} />
            {t('tools.watermark.horizontal')}</label
          >
        </div>
      </div>
      <button class="link-btn" onclick={() => (file = null)}>{t('common.removeFile')}</button>
    </section>
  {/if}
  <ActionBar {busy}>
    <button class="btn-primary" onclick={action} disabled={busy || !file || !text.trim()}>
      {t(toolActionKey('watermark'))}
    </button>
  </ActionBar>
</main>
