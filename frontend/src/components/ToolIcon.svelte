<script lang="ts">
  import type { IconName } from '../lib/icons';
  import type { Category } from '../tools/catalog';
  import Icon from './Icon.svelte';

  let {
    icon,
    category,
    size = 'md',
  }: { icon: IconName; category: Category; size?: 'sm' | 'md' } = $props();
</script>

<span class="tile {size}" data-category={category}>
  <Icon name={icon} size={size === 'sm' ? 18 : 22} />
</span>

<style>
  .tile {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
    color: var(--accent);
    background: var(--accent-soft);
    border-radius: var(--radius-md);
  }

  .sm {
    width: var(--size-tile-sm);
    height: var(--size-tile-sm);
    border-radius: var(--radius-sm);
  }

  .md {
    width: var(--size-tile-md);
    height: var(--size-tile-md);
  }
</style>
