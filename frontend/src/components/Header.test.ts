import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { setLocale } from '../lib/i18n/index.svelte';
import { setTheme } from '../lib/theme.svelte';
import Header from './Header.svelte';

describe('Header theme button', () => {
  beforeEach(() => {
    setLocale('en');
    setTheme('dark');
  });

  afterEach(() => {
    cleanup();
    setTheme('auto');
  });

  it('applies and names the next theme on each click', async () => {
    render(Header);

    const steps = [
      ['terminal', 'Terminal theme'],
      ['arcade', 'Arcade theme'],
      ['glass', 'Glass theme'],
    ];
    for (const [id, label] of steps) {
      await fireEvent.click(screen.getByRole('button', { name: /Change theme/ }));
      expect(document.documentElement.dataset.theme).toBe(id);
      expect(screen.getByRole('button', { name: `Change theme: ${label}` })).toBeInTheDocument();
    }
  });

  it('remembers the chosen theme', async () => {
    render(Header);

    await fireEvent.click(screen.getByRole('button', { name: /Change theme/ }));

    expect(localStorage.getItem('pdfutils.theme')).toBe('terminal');
  });

  it('papel: header labels the paper theme', async () => {
    setTheme('glass');
    render(Header);

    await fireEvent.click(screen.getByRole('button', { name: /Change theme/ }));

    expect(document.documentElement.dataset.theme).toBe('paper');
    expect(screen.getByRole('button', { name: 'Change theme: Paper theme' })).toBeInTheDocument();
  });
});
