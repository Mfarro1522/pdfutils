<script lang="ts">
  import Header from '../components/Header.svelte';
  import ResultPanel from '../components/ResultPanel.svelte';
  import { t } from '../lib/i18n/index.svelte';
  import { goHome } from '../lib/router.svelte';
  import { ghostscriptAvailable, type ToolResult } from '../lib/run';
  import { toolDef, toolNameKey } from '../tools/catalog';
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
  import type { Component } from 'svelte';
  import { onMount } from 'svelte';

  let { id }: { id: string } = $props();

  const def = $derived(toolDef(id));

  interface ViewProps {
    run: (fn: () => Promise<ToolResult>) => Promise<void>;
    busy?: boolean;
    gsAvailable?: boolean;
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
  let error = $state('');
  let gsAvailable = $state(false);
  // Central busy flag: while set, every view action button is disabled
  // and the spinner shows, so an operation can never be submitted
  // twice concurrently.
  let busy = $state(false);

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
  async function run(fn: () => Promise<ToolResult>): Promise<void> {
    if (busy) return;
    busy = true;
    error = '';
    try {
      result = await fn();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

<svelte:window
  onkeydown={(event) => {
    if (event.key === 'Escape') goHome();
  }}
/>

{#if def}
  <Header title={t(toolNameKey(def.id))} back={true} />
  {#if result}
    <main class="tool">
      <ResultPanel {result} onanother={() => (result = null)} />
    </main>
  {:else}
    {@const View = views[def.id]}
    {#if View}
      <View {run} {busy} {gsAvailable} />
    {/if}
    {#if error}
      <p class="error" role="alert">
        <strong>{t('common.errorTitle')}</strong>
        {error}
      </p>
    {/if}
  {/if}
{:else}
  <Header back={true} />
  <main class="tool">
    <p class="muted">{t('common.unknownTool')}</p>
  </main>
{/if}

<style>
  .error {
    position: sticky;
    bottom: var(--space-8);
    margin: 0 var(--space-5);
    padding: var(--space-3);
    background: var(--color-danger);
    color: var(--color-on-danger);
    border-radius: var(--radius-md);
    font-size: var(--text-sm);
  }
</style>
