<script lang="ts">
  import ActionBar from '../../components/ActionBar.svelte';
  import DropZone from '../../components/DropZone.svelte';
  import FileList from '../../components/FileList.svelte';
  import type { PickedFile } from '../../lib/filesvc.svelte';
  import { t } from '../../lib/i18n/index.svelte';
  import { runTool, type ToolResult } from '../../lib/run';
  import { toolAccept, toolActionKey, toolSuffixKey } from '../catalog';

  const dropSpec = toolAccept('merge');

  let {
    run,
    busy = false,
  }: {
    run: (fn: () => Promise<ToolResult>) => Promise<void>;
    busy?: boolean;
  } = $props();

  let files = $state<PickedFile[]>([]);

  function remove(index: number): void {
    files = files.filter((_, i) => i !== index);
  }

  function reorder(from: number, to: number): void {
    if (to < 0 || to >= files.length) return;
    const next = [...files];
    const [moved] = next.splice(from, 1);
    next.splice(to, 0, moved);
    files = next;
  }

  async function action(): Promise<void> {
    await run(() =>
      runTool(
        'merge',
        files.map((f) => f.path),
        t(toolSuffixKey('merge')),
        {},
      ),
    );
  }
</script>

<main class="tool">
  <DropZone
    compact={files.length > 0}
    {...dropSpec}
    onFiles={(incoming) => (files = [...files, ...incoming])}
  />
  {#if files.length}
    <FileList
      {files}
      reorderable
      onremove={remove}
      onreorder={reorder}
      onclear={() => (files = [])}
    />
  {/if}
  <ActionBar {busy}>
    <button
      class="btn-primary"
      onclick={action}
      disabled={busy || files.length < 2}
      title={files.length < 2 ? t('common.needFiles') : ''}
    >
      {t(toolActionKey('merge'))}
    </button>
  </ActionBar>
</main>
