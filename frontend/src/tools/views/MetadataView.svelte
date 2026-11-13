<script lang="ts">
  import ActionBar from '../../components/ActionBar.svelte';
  import DropZone from '../../components/DropZone.svelte';
  import FileCard from '../../components/FileCard.svelte';
  import type { PickedFile } from '../../lib/filesvc.svelte';
  import { t } from '../../lib/i18n/index.svelte';
  import { runTool, type ToolResult } from '../../lib/run';
  import { toolAccept, toolActionKey, toolSuffixKey } from '../catalog';

  let {
    run,
    busy = false,
    onError,
    clearError,
  }: {
    run: (fn: () => Promise<ToolResult>) => Promise<void>;
    busy?: boolean;
    onError?: (err: unknown) => void;
    clearError?: () => void;
  } = $props();

  const dropSpec = toolAccept('metadata');
  let file = $state<PickedFile | null>(null);
  let mode = $state<'get' | 'set' | 'clear'>('get');
  let title = $state('');
  let author = $state('');
  let subject = $state('');
  let keywords = $state('');
  let current = $state<Record<string, string> | null>(null);
  // "View" runs in place instead of through Tool.run, so it keeps its
  // own loading guard.
  let loading = $state(false);

  async function action(): Promise<void> {
    if (!file || busy || loading) return;
    if (mode === 'get') {
      loading = true;
      clearError?.();
      try {
        const res = await runTool('metadata', [file.path], t(toolSuffixKey('metadata')), { mode });
        current = Object.fromEntries(
          Object.entries(res.Info ?? {}).map(([k, v]) => [k, String(v)]),
        );
      } catch (err) {
        current = null;
        onError?.(err);
      } finally {
        loading = false;
      }
      return;
    }
    await run(() =>
      runTool('metadata', [file!.path], t(toolSuffixKey('metadata')), {
        mode,
        title,
        author,
        subject,
        keywords,
      }),
    );
  }
</script>

<main class="tool">
  {#if file}
    <FileCard name={file.name} onremove={() => ((file = null), (current = null))} />
  {:else}
    <DropZone {...dropSpec} onFiles={(f) => (file = f[0] ?? null)} />
  {/if}
  {#if file}
    <section class="panel options">
      <div class="field">
        <span class="label">{t('tools.metadata.modeLabel')}</span>
        <div class="radio-row">
          <label
            ><input type="radio" name="md-mode" value="get" bind:group={mode} />
            {t('tools.metadata.get')}</label
          >
          <label
            ><input type="radio" name="md-mode" value="set" bind:group={mode} />
            {t('tools.metadata.set')}</label
          >
          <label
            ><input type="radio" name="md-mode" value="clear" bind:group={mode} />
            {t('tools.metadata.clear')}</label
          >
        </div>
      </div>

      {#if mode === 'get'}
        {#if current}
          {#if Object.keys(current).length === 0}
            <p class="muted">{t('tools.metadata.noProperties')}</p>
          {:else}
            <h3>{t('tools.metadata.currentLabel')}</h3>
            <dl>
              {#each Object.entries(current) as [key, value] (key)}
                <div>
                  <dt>{key}</dt>
                  <dd>{value}</dd>
                </div>
              {/each}
            </dl>
          {/if}
        {/if}
      {:else if mode === 'set'}
        <div class="field">
          <label for="md-title">{t('tools.metadata.titleLabel')}</label>
          <input id="md-title" class="input" bind:value={title} />
        </div>
        <div class="field">
          <label for="md-author">{t('tools.metadata.authorLabel')}</label>
          <input id="md-author" class="input" bind:value={author} />
        </div>
        <div class="field">
          <label for="md-subject">{t('tools.metadata.subjectLabel')}</label>
          <input id="md-subject" class="input" bind:value={subject} />
        </div>
        <div class="field">
          <label for="md-keywords">{t('tools.metadata.keywordsLabel')}</label>
          <input id="md-keywords" class="input" bind:value={keywords} />
        </div>
      {/if}
    </section>
  {/if}
  <ActionBar {busy}>
    <button
      class="btn-primary"
      onclick={action}
      disabled={busy ||
        loading ||
        !file ||
        (mode === 'set' && !title && !author && !subject && !keywords)}
    >
      {mode === 'get' ? t('tools.metadata.get') : t(toolActionKey('metadata'))}
    </button>
  </ActionBar>
</main>

<style>
  dl {
    margin: 0;
    border: 1px solid var(--color-border);
    border-radius: var(--radius-md);
    overflow: hidden;
  }

  dl > div {
    display: grid;
    grid-template-columns: minmax(6rem, 1fr) 3fr;
    gap: var(--space-3);
    padding: var(--space-2) var(--space-3);
    font-size: var(--text-sm);
    border-bottom: 1px solid var(--color-border);
  }

  dl > div:last-child {
    border-bottom: none;
  }

  dt {
    color: var(--color-text-muted);
  }

  dd {
    margin: 0;
    overflow-wrap: anywhere;
  }
</style>
