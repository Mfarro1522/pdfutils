<script lang="ts">
  import Header from '../components/Header.svelte';
  import DropZone from '../components/DropZone.svelte';
  import { t, tn } from '../lib/i18n/index.svelte';
  import { goHome } from '../lib/router.svelte';
  import { toolActionKey, toolNameKey, toolDef } from '../tools/catalog';

  let { id }: { id: string } = $props();

  const def = $derived(toolDef(id));

  let files = $state<File[]>([]);

  function addFiles(incoming: File[]): void {
    files = [...files, ...incoming];
  }

  function removeAt(index: number): void {
    files = files.filter((_, i) => i !== index);
  }

  function clear(): void {
    files = [];
  }
</script>

<svelte:window
  onkeydown={(event) => {
    if (event.key === 'Escape') goHome();
  }}
/>

{#if def}
  <Header title={t(toolNameKey(def.id))} back={true} />
  <main class="tool">
    <DropZone onFiles={addFiles} />
    {#if files.length > 0}
      <section class="panel">
        <div class="panel-head">
          <h2>{t('tool.filesTitle')}</h2>
          <span class="muted">{tn('common.selectedFiles', files.length)}</span>
          <span class="spacer"></span>
          <button class="link-btn" onclick={clear}>{t('common.clear')}</button>
        </div>
        <ul>
          {#each files as file, index (index)}
            <li>
              <span class="filename">{file.name}</span>
              <button
                class="link-btn"
                onclick={() => removeAt(index)}
                aria-label="{t('common.removeFile')}: {file.name}"
              >
                {t('common.removeFile')}
              </button>
            </li>
          {/each}
        </ul>
      </section>
    {/if}
    <section class="panel">
      <h2>{t('tool.optionsTitle')}</h2>
      <p class="muted">{t('tool.optionsPlaceholder')}</p>
    </section>
  </main>
  <footer class="actionbar">
    <button class="btn-primary" disabled title={t('common.comingSoon')}>
      {t(toolActionKey(def.id))}
    </button>
  </footer>
{:else}
  <Header back={true} />
  <main class="tool">
    <p class="muted">{t('tool.unknown')}</p>
  </main>
{/if}

<style>
  .tool {
    max-width: 45rem;
    margin: 0 auto;
    padding: var(--space-5);
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }

  .panel {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .panel-head {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }

  .panel-head h2 {
    font-size: var(--text-base);
  }

  .spacer {
    flex: 1;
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

  .filename {
    overflow-wrap: anywhere;
  }

  .actionbar {
    position: sticky;
    bottom: 0;
    display: flex;
    justify-content: flex-end;
    padding: var(--space-3) var(--space-5);
  }
</style>
