<script lang="ts">
  import { onMount } from 'svelte';
  import Header from '../components/Header.svelte';
  import ToolCard from '../components/ToolCard.svelte';
  import { t } from '../lib/i18n/index.svelte';
  import { toolsAvailability, type AvailabilityInfo } from '../lib/run';
  import { catalog, categories, categoryLabelKey } from '../tools/catalog';

  // Outside Wails (plain browser) every card stays disabled; inside,
  // availability comes from the Go registry.
  let availability = $state<Record<string, AvailabilityInfo>>({});

  onMount(() => {
    toolsAvailability()
      .then((map) => (availability = map))
      .catch(() => undefined);
  });
</script>

<Header />
<main class="home">
  <div class="hero">
    <h1>{t('app.name')}</h1>
    <p class="tagline">{t('app.tagline')}</p>
  </div>
  {#each categories as category (category)}
    <section class="category">
      <h2>{t(categoryLabelKey(category))}</h2>
      <div class="grid">
        {#each catalog.filter((tool) => tool.category === category) as tool (tool.id)}
          <ToolCard {tool} info={availability[tool.id] ?? { available: false }} />
        {/each}
      </div>
    </section>
  {/each}
</main>

<style>
  .home {
    max-width: 60rem;
    margin: 0 auto;
    padding: var(--space-5);
    display: flex;
    flex-direction: column;
    gap: var(--space-6);
  }

  .hero {
    text-align: center;
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-4) 0;
  }

  .tagline {
    color: var(--color-text-muted);
  }

  .category {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(13.75rem, 1fr));
    gap: var(--space-4);
  }
</style>
