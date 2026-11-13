<script lang="ts">
  import ActionBar from '../../components/ActionBar.svelte';
  import DropZone from '../../components/DropZone.svelte';
  import FileList from '../../components/FileList.svelte';
  import type { PickedFile } from '../../lib/filesvc.svelte';
  import { t } from '../../lib/i18n/index.svelte';
  import { runTool, type ToolResult } from '../../lib/run';
  import { toolAccept, toolActionKey, toolSuffixKey } from '../catalog';

  const dropSpec = toolAccept('office');

  let {
    run,
    busy = false,
  }: {
    run: (fn: () => Promise<ToolResult>) => Promise<void>;
    busy?: boolean;
  } = $props();

  let files = $state<PickedFile[]>([]);

  async function action(): Promise<void> {
    await run(() =>
      runTool(
        'office',
        files.map((f) => f.path),
        t(toolSuffixKey('office')),
        {},
      ),
    );
  }
</script>

<main class="tool">
  <DropZone
    {...dropSpec}
    compact={files.length > 0}
    onFiles={(incoming) => (files = [...files, ...incoming])}
  />
  {#if files.length}
    <FileList
      {files}
      onremove={(index) => (files = files.filter((_, i) => i !== index))}
      onclear={() => (files = [])}
    />
  {/if}
  <p class="muted">{t('tools.office.supported')}</p>
  <ActionBar {busy}>
    <button class="btn-primary" onclick={action} disabled={busy || files.length === 0}>
      {t(toolActionKey('office'))}
    </button>
  </ActionBar>
</main>
