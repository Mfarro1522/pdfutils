<script lang="ts">
  import { i18n, t } from './lib/i18n/index.svelte';
  import { router } from './lib/router.svelte';
  import Home from './routes/Home.svelte';
  import Tool from './routes/Tool.svelte';

  $effect(() => {
    document.documentElement.lang = i18n.locale;
    document.title = t('app.name');
  });
</script>

{#if router.route.name === 'home'}
  <Home />
{:else}
  <Tool id={router.route.id} />
{/if}
