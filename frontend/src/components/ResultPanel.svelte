<script lang="ts">
  import { t, tn } from '../lib/i18n/index.svelte';
  import { OpenFile, OpenFolder, type ToolResult } from '../lib/run';

  let { result, onanother }: { result: ToolResult; onanother: () => void } = $props();

  function base(path: string): string {
    const parts = path.split(/[\\/]/);
    return parts[parts.length - 1] || path;
  }

  const pagesWithoutText = $derived(Number(result.Info?.pagesWithoutText ?? 0));

  const compressInfo = $derived.by(() => {
    const info = result.Info;
    if (!info || info.beforeBytes === undefined) return null;
    const before = Number(info.beforeBytes);
    const after = Number(info.afterBytes);
    if (!Number.isFinite(before) || !Number.isFinite(after) || before <= 0) return null;
    const pct = Math.max(0, Math.round((1 - after / before) * 100));
    return {
      before: (before / 1024 / 1024).toFixed(2),
      after: (after / 1024 / 1024).toFixed(2),
      pct,
    };
  });
</script>

<section class="panel">
  <h2>{t('result.success')}</h2>
  {#if compressInfo}
    <p class="muted">
      {t('tools.compress.before')}: {compressInfo.before} MB ·
      {t('tools.compress.after')}: {compressInfo.after} MB ·
      {compressInfo.pct} % {t('tools.compress.saved')}
    </p>
  {/if}
  {#if pagesWithoutText > 0}
    <p class="muted">{tn('tools.pdfoffice.pagesWithoutText', pagesWithoutText)}</p>
  {/if}
  <p class="muted">{t('result.savedNextTo')}</p>
  <ul>
    {#each result.Outputs as out (out)}
      <li>
        <span class="name">{base(out)}</span>
        <span class="actions">
          <button class="link-btn" onclick={() => void OpenFile(out)}>
            {t('common.openFile')}
          </button>
        </span>
      </li>
    {/each}
  </ul>
  <div class="buttons">
    <button class="link-btn" onclick={() => void OpenFolder(result.Outputs[0])}>
      {t('common.openFolder')}
    </button>
    <button class="btn-primary" onclick={onanother}>{t('common.processAnother')}</button>
  </div>
</section>

<style>
  section {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  ul {
    display: flex;
    flex-direction: column;
  }

  li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    padding: var(--space-2) 0;
    border-bottom: 1px solid var(--color-border);
  }

  li:last-child {
    border-bottom: none;
  }

  .name {
    overflow-wrap: anywhere;
  }

  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-3);
  }
</style>
