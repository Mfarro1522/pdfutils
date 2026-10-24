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
  let angle = $state(90);
  let pages = $state('');

  async function action(): Promise<void> {
    if (!file) return;
    await run(() =>
      runTool('rotate', [file!.path], t(toolSuffixKey('rotate')), {
        angle,
        pages: pages.trim(),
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
        <label for="rotate-angle">{t('tools.rotate.angleLabel')}</label>
        <select id="rotate-angle" class="input" bind:value={angle}>
          <option value={90}>90°</option>
          <option value={180}>180°</option>
          <option value={270}>270°</option>
        </select>
      </div>
      <div class="field">
        <label for="rotate-pages">{t('tools.rotate.pagesLabel')}</label>
        <input
          id="rotate-pages"
          class="input"
          bind:value={pages}
          placeholder={t('tools.rotate.pagesPlaceholder')}
        />
      </div>
      <button class="link-btn" onclick={() => (file = null)}>{t('common.removeFile')}</button>
    </section>
  {/if}
  <ActionBar {busy}>
    <button class="btn-primary" onclick={action} disabled={busy || !file}>
      {t(toolActionKey('rotate'))}
    </button>
  </ActionBar>
</main>
