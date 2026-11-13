<script lang="ts">
  import { hasVisibleDetail, parseError, type ParsedError } from '../lib/errors';
  import { t, tn } from '../lib/i18n/index.svelte';
  import { OpenFile, OpenFolder, type ToolResult } from '../lib/run';
  import Icon from './Icon.svelte';

  let { result, onanother }: { result: ToolResult; onanother: () => void } = $props();

  let openError = $state<ParsedError | null>(null);

  function base(path: string): string {
    const parts = path.split(/[\\/]/);
    return parts[parts.length - 1] || path;
  }

  async function tryOpen(fn: () => Promise<void>): Promise<void> {
    openError = null;
    try {
      await fn();
    } catch (err) {
      const parsed = parseError(err);
      if (parsed.code !== 'cancelled') openError = parsed;
    }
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

<section class="panel result">
  <div class="head">
    <span class="tile"><Icon name="check" size={28} /></span>
    <h2>{t('result.success')}</h2>
  </div>
  {#if compressInfo}
    <div class="savings">
      <dl>
        <div>
          <dt>{t('tools.compress.before')}</dt>
          <dd>{compressInfo.before} MB</dd>
        </div>
        <div>
          <dt>{t('tools.compress.after')}</dt>
          <dd>{compressInfo.after} MB</dd>
        </div>
        <div class="saved">
          <dt>{t('tools.compress.saved')}</dt>
          <dd>{compressInfo.pct} %</dd>
        </div>
      </dl>
      <div class="bar" aria-hidden="true">
        <span style:width="{100 - compressInfo.pct}%"></span>
      </div>
    </div>
  {/if}
  {#if pagesWithoutText > 0}
    <p class="notice">
      <Icon name="alert" size={18} />
      <span>{tn('tools.pdfoffice.pagesWithoutText', pagesWithoutText)}</span>
    </p>
  {/if}
  <div class="outputs">
    <p class="muted">{t('result.savedNextTo')}</p>
    <ul>
      {#each result.Outputs as out (out)}
        <li>
          <span class="file-icon"><Icon name="file" size={18} /></span>
          <span class="name">{base(out)}</span>
          <button class="btn-ghost btn-sm" onclick={() => void tryOpen(() => OpenFile(out))}>
            <Icon name="external" size={16} />
            {t('common.openFile')}
          </button>
        </li>
      {/each}
    </ul>
  </div>
  {#if openError}
    <div class="notice danger" role="alert">
      <Icon name="alert" size={18} />
      <div>
        <p>{openError.message}</p>
        {#if hasVisibleDetail(openError)}
          <p class="muted">{openError.detail}</p>
        {/if}
      </div>
    </div>
  {/if}
  <div class="buttons">
    <button class="btn-secondary" onclick={() => void tryOpen(() => OpenFolder(result.Outputs[0]))}>
      <Icon name="folder" size={16} />
      {t('common.openFolder')}
    </button>
    <button class="btn-primary" onclick={onanother}>{t('common.processAnother')}</button>
  </div>
</section>

<style>
  .result {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    margin: auto 0;
  }

  .head {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-3);
  }

  .tile {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: var(--size-tile-lg);
    height: var(--size-tile-lg);
    border-radius: var(--radius-full);
    color: var(--color-success);
    background: var(--color-success-soft);
    animation: pop var(--duration-base) var(--ease);
  }

  @keyframes pop {
    from {
      transform: scale(0.8);
      opacity: 0;
    }
  }

  h2 {
    font-size: var(--text-xl);
    font-weight: 700;
  }

  .savings {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding: var(--space-4);
    background: var(--color-bg);
    border-radius: var(--radius-md);
  }

  dl {
    margin: 0;
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: var(--space-3);
  }

  dt {
    font-size: var(--text-xs);
    color: var(--color-text-muted);
  }

  dt::first-letter {
    text-transform: uppercase;
  }

  dd {
    margin: 0;
    font-size: var(--text-lg);
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }

  .saved dd {
    color: var(--color-success);
  }

  .bar {
    height: var(--space-2);
    border-radius: var(--radius-full);
    background: var(--color-sunken);
    overflow: hidden;
  }

  .bar span {
    display: block;
    height: 100%;
    border-radius: var(--radius-full);
    background: var(--color-success);
  }

  .notice {
    display: flex;
    gap: var(--space-2);
    padding: var(--space-3);
    font-size: var(--text-sm);
    color: var(--color-warning);
    background: var(--color-warning-soft);
    border-radius: var(--radius-md);
  }

  .notice :global(svg) {
    flex: none;
    margin-top: var(--space-1);
  }

  .notice.danger {
    color: var(--color-text);
    background: var(--color-danger-soft);
    border: 1px solid var(--color-danger);
  }

  .notice.danger > :global(svg) {
    color: var(--color-danger);
  }

  .outputs {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  /* Splitting a long PDF can produce hundreds of outputs. */
  ul {
    display: flex;
    flex-direction: column;
    max-height: 15rem;
    overflow-y: auto;
    border: 1px solid var(--color-border);
    border-radius: var(--radius-md);
  }

  li {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-2) var(--space-2) var(--space-3);
    border-bottom: 1px solid var(--color-border);
  }

  li:last-child {
    border-bottom: none;
  }

  .file-icon {
    display: inline-flex;
    flex: none;
    color: var(--color-text-muted);
  }

  .name {
    flex: 1;
    min-width: 0;
    font-size: var(--text-sm);
    font-weight: 500;
    overflow-wrap: anywhere;
  }

  .buttons {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: var(--space-3);
  }
</style>
