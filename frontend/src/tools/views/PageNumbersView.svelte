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
  let format = $state<'n' | 'n-of-total'>('n');
  let position = $state('bottom-center');
  let start = $state(1);

  const positions = [
    'bottom-center',
    'bottom-right',
    'bottom-left',
    'top-center',
    'top-right',
    'top-left',
  ] as const;

  async function action(): Promise<void> {
    if (!file) return;
    await run(() =>
      runTool('pagenumbers', [file!.path], t(toolSuffixKey('pagenumbers')), {
        format,
        position,
        start,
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
        <label for="pn-format">{t('tools.pagenumbers.formatLabel')}</label>
        <select id="pn-format" class="input" bind:value={format}>
          <option value="n">{t('tools.pagenumbers.plain')}</option>
          <option value="n-of-total">{t('tools.pagenumbers.ofTotal')}</option>
        </select>
      </div>
      <div class="field">
        <label for="pn-position">{t('tools.pagenumbers.positionLabel')}</label>
        <select id="pn-position" class="input" bind:value={position}>
          {#each positions as pos (pos)}
            <option value={pos}>{t(`tools.pagenumbers.pos-${pos}`)}</option>
          {/each}
        </select>
      </div>
      <div class="field">
        <label for="pn-start">{t('tools.pagenumbers.startLabel')}</label>
        <input id="pn-start" class="input" type="number" min="1" bind:value={start} />
      </div>
      <button class="link-btn" onclick={() => (file = null)}>{t('common.removeFile')}</button>
    </section>
  {/if}
  <ActionBar {busy}>
    <button class="btn-primary" onclick={action} disabled={busy || !file || start < 1}>
      {t(toolActionKey('pagenumbers'))}
    </button>
  </ActionBar>
</main>
