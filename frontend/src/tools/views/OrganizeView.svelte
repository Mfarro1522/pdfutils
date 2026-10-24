<script lang="ts">
  import ActionBar from '../../components/ActionBar.svelte';
  import DropZone from '../../components/DropZone.svelte';
  import Thumbnails from '../../components/Thumbnails.svelte';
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
  let order = $state<number[]>([]);

  const orderKey = $derived(order.join(','));

  async function action(): Promise<void> {
    if (!file || order.length === 0) return;
    await run(() =>
      runTool('organize', [file!.path], t(toolSuffixKey('organize')), {
        order: order.join(','),
      }),
    );
  }
</script>

<main class="tool">
  {#if file}
    <p class="filename">{file.name}</p>
    <Thumbnails
      {file}
      {order}
      onload={(pageCount) => (order = Array.from({ length: pageCount }, (_, i) => i + 1))}
      onreorder={(from, to) => {
        if (to < 0 || to >= order.length) return;
        const next = [...order];
        const [moved] = next.splice(from, 1);
        next.splice(to, 0, moved);
        order = next;
      }}
      onremove={(index) => (order = order.filter((_, i) => i !== index))}
    />
    <button class="link-btn" onclick={() => ((file = null), (order = []))}>
      {t('common.removeFile')}
    </button>
  {:else}
    <DropZone
      accept=".pdf,application/pdf"
      multiple={false}
      onFiles={(files) => {
        file = files[0] ?? null;
        order = [];
      }}
    />
  {/if}
  <ActionBar {busy}>
    <button
      class="btn-primary"
      onclick={action}
      disabled={busy || !file || order.length === 0}
      title={order.length === 0 ? t('common.needFiles') : ''}
      data-order={orderKey}
    >
      {t(toolActionKey('organize'))}
    </button>
  </ActionBar>
</main>
