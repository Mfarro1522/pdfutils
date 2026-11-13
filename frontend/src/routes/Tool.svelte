<script lang="ts">
  import Header from '../components/Header.svelte';
  import Icon from '../components/Icon.svelte';
  import ResultPanel from '../components/ResultPanel.svelte';
  import { hasVisibleDetail, parseError, type ParsedError } from '../lib/errors';
  import { t } from '../lib/i18n/index.svelte';
  import { goHome } from '../lib/router.svelte';
  import { cancelOperation, ghostscriptAvailable, type ToolResult } from '../lib/run';
  import { toolDef } from '../tools/catalog';
  import CompressView from '../tools/views/CompressView.svelte';
  import ExtractView from '../tools/views/ExtractView.svelte';
  import ImagesView from '../tools/views/ImagesView.svelte';
  import MergeView from '../tools/views/MergeView.svelte';
  import MetadataView from '../tools/views/MetadataView.svelte';
  import OfficeView from '../tools/views/OfficeView.svelte';
  import OcrView from '../tools/views/OcrView.svelte';
  import OrganizeView from '../tools/views/OrganizeView.svelte';
  import PdfOfficeView from '../tools/views/PdfOfficeView.svelte';
  import PageNumbersView from '../tools/views/PageNumbersView.svelte';
  import ProtectView from '../tools/views/ProtectView.svelte';
  import RotateView from '../tools/views/RotateView.svelte';
  import SplitView from '../tools/views/SplitView.svelte';
  import UnlockView from '../tools/views/UnlockView.svelte';
  import WatermarkView from '../tools/views/WatermarkView.svelte';
  import { onMount, setContext, type Component } from 'svelte';

  let { id }: { id: string } = $props();

  const def = $derived(toolDef(id));

  interface ViewProps {
    run: (fn: (signal: AbortSignal) => Promise<ToolResult>) => Promise<void>;
    busy?: boolean;
    gsAvailable?: boolean;
    onError?: (err: unknown) => void;
    clearError?: () => void;
  }

  const views: Record<string, Component<ViewProps>> = {
    merge: MergeView,
    split: SplitView,
    compress: CompressView,
    rotate: RotateView,
    organize: OrganizeView,
    extract: ExtractView,
    images: ImagesView,
    office: OfficeView,
    pdfoffice: PdfOfficeView,
    ocr: OcrView,
    watermark: WatermarkView,
    pagenumbers: PageNumbersView,
    metadata: MetadataView,
    protect: ProtectView,
    unlock: UnlockView,
  };

  let result = $state<ToolResult | null>(null);
  let error = $state<ParsedError | null>(null);
  let gsAvailable = $state(false);
  // Central busy flag: while set, every view action button is disabled
  // and the spinner shows, so an operation can never be submitted
  // twice concurrently.
  let busy = $state(false);
  let controller: AbortController | null = null;

  function reportError(err: unknown): void {
    const parsed = parseError(err);
    if (parsed.code === 'cancelled') {
      error = null;
      return;
    }
    error = parsed;
  }

  function clearError(): void {
    error = null;
  }

  function cancel(): void {
    controller?.abort();
    void cancelOperation();
  }

  setContext('tool-cancel', cancel);

  onMount(async () => {
    try {
      gsAvailable = await ghostscriptAvailable();
    } catch {
      // Outside Wails every tool stays interactive for layout testing.
    }
  });

  // The shared execution flow: views hand over a thunk, Tool keeps the
  // busy lock, the error handling and swaps in the result panel on
  // success.
  async function run(fn: (signal: AbortSignal) => Promise<ToolResult>): Promise<void> {
    if (busy) return;
    busy = true;
    error = null;
    const ac = new AbortController();
    controller = ac;
    try {
      result = await fn(ac.signal);
    } catch (err) {
      reportError(err);
    } finally {
      if (controller === ac) controller = null;
      busy = false;
    }
  }

  function handleKeydown(event: KeyboardEvent): void {
    const target = event.target instanceof HTMLElement ? event.target : null;
    if (event.key === 'Escape') {
      if (busy) return;
      if (target && target.matches('input, textarea, select')) {
        target.blur();
        return;
      }
      goHome();
      return;
    }
    if (
      event.key === 'Enter' &&
      !event.defaultPrevented &&
      !event.isComposing &&
      !busy &&
      !result
    ) {
      if (target?.closest('button, select, textarea, .dropzone')) return;
      const primary = document.querySelector<HTMLButtonElement>('.actionbar .btn-primary');
      if (primary && !primary.disabled) {
        event.preventDefault();
        primary.click();
      }
    }
  }
</script>

<svelte:window onkeydown={handleKeydown} />

{#if def}
  <Header tool={def} back={true} backDisabled={busy} />
  {#if result}
    <main class="tool">
      <ResultPanel {result} onanother={() => (result = null)} />
    </main>
  {:else}
    {@const View = views[def.id]}
    {#if View}
      <View {run} {busy} {gsAvailable} onError={reportError} {clearError} />
    {/if}
    {#if error}
      <div class="error" role="alert">
        <Icon name="alert" size={20} />
        <div class="error-body">
          <p>
            <strong>{t('common.errorTitle')}</strong>
            {error.message}
          </p>
          {#if hasVisibleDetail(error)}
            <p class="muted detail">{error.detail}</p>
          {/if}
        </div>
        <button class="btn-icon" onclick={clearError} aria-label={t('common.dismiss')}>
          <Icon name="x" size={16} />
        </button>
      </div>
    {/if}
  {/if}
{:else}
  <Header back={true} backDisabled={busy} />
  <main class="tool">
    <p class="muted">{t('common.unknownTool')}</p>
  </main>
{/if}

<style>
  /* Floats above the action bar so it never pushes the view around. */
  .error {
    position: fixed;
    z-index: 20;
    bottom: calc(var(--space-8) + var(--space-3));
    left: 50%;
    transform: translateX(-50%);
    width: min(48rem - 2 * var(--space-5), 100vw - 2 * var(--space-5));
    display: flex;
    align-items: flex-start;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-3) var(--space-3) var(--space-4);
    background: var(--color-danger-soft);
    color: var(--color-text);
    border: 1px solid var(--color-danger);
    border-radius: var(--radius-md);
    box-shadow: var(--shadow-lg);
    font-size: var(--text-sm);
  }

  .error > :global(svg) {
    flex: none;
    color: var(--color-danger);
  }

  .error-body {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }

  .error .detail {
    margin-top: var(--space-1);
    font-size: var(--text-xs);
  }

  .error strong {
    display: block;
  }
</style>
