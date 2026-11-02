<script lang="ts">
  import { onMount } from 'svelte';
  import Header from '../components/Header.svelte';
  import Icon from '../components/Icon.svelte';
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
  <div class="intro">
    <h1>{t('home.title')}</h1>
    <p class="tagline">
      <Icon name="shield" size={16} />
      {t('app.tagline')}
    </p>
  </div>
  <!-- Each category spans as many columns as it has tools: the catalog
       tiles into full rows of five without holes. -->
  <div class="categories">
    {#each categories as category (category)}
      {@const tools = catalog.filter((tool) => tool.category === category)}
      <section class="category" data-category={category} style:--span={tools.length}>
        <h2>{t(categoryLabelKey(category))}</h2>
        <div class="grid">
          {#each tools as tool (tool.id)}
            <ToolCard {tool} info={availability[tool.id] ?? { available: false }} />
          {/each}
        </div>
      </section>
    {/each}
  </div>
</main>

<style>
  .home {
    flex: 1;
    width: 100%;
    max-width: 76rem;
    margin: 0 auto;
    padding: var(--space-5);
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    animation: view-in var(--duration-base) var(--ease);
  }

  .intro {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: space-between;
    gap: var(--space-1) var(--space-5);
  }

  .tagline {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    align-self: center;
    color: var(--color-text-muted);
    font-size: var(--text-sm);
  }

  .tagline :global(svg) {
    color: var(--color-success);
  }

  .categories {
    display: grid;
    grid-template-columns: repeat(5, minmax(0, 1fr));
    gap: var(--space-5) var(--space-3);
  }

  .category {
    grid-column: span var(--span);
    display: grid;
    grid-template-columns: subgrid;
    grid-template-rows: auto 1fr;
    row-gap: var(--space-3);
  }

  h2 {
    grid-column: 1 / -1;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--text-xs);
    font-weight: 700;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
    color: var(--color-text-muted);
  }

  h2::before {
    content: '';
    width: var(--space-2);
    height: var(--space-2);
    border-radius: var(--radius-full);
    background: var(--accent);
  }

  .grid {
    grid-column: 1 / -1;
    display: grid;
    grid-template-columns: subgrid;
  }

  /* Five columns get too narrow on small windows: stack the categories. */
  @media (max-width: 62rem) {
    .categories {
      grid-template-columns: minmax(0, 1fr);
    }

    .category {
      grid-column: auto;
      grid-template-columns: minmax(0, 1fr);
    }

    .grid {
      grid-template-columns: repeat(auto-fill, minmax(11.5rem, 1fr));
      gap: var(--space-3);
    }
  }
</style>
