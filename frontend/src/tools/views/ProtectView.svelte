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
  let userPw = $state('');
  let ownerPw = $state('');

  async function action(): Promise<void> {
    if (!file) return;
    await run(() =>
      runTool('protect', [file!.path], t(toolSuffixKey('protect')), {
        userPw,
        ownerPw,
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
        <label for="pt-user">{t('tools.protect.userPwLabel')}</label>
        <input
          id="pt-user"
          class="input"
          type="password"
          autocomplete="new-password"
          bind:value={userPw}
        />
      </div>
      <div class="field">
        <label for="pt-owner">{t('tools.protect.ownerPwLabel')}</label>
        <input
          id="pt-owner"
          class="input"
          type="password"
          autocomplete="new-password"
          bind:value={ownerPw}
        />
      </div>
      <p class="muted">{t('tools.protect.hint')}</p>
      <button class="link-btn" onclick={() => (file = null)}>{t('common.removeFile')}</button>
    </section>
  {/if}
  <ActionBar {busy}>
    <button class="btn-primary" onclick={action} disabled={busy || !file || (!userPw && !ownerPw)}>
      {t(toolActionKey('protect'))}
    </button>
  </ActionBar>
</main>
