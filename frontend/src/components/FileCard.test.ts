import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { setLocale } from '../lib/i18n/index.svelte';
import FileCard from './FileCard.svelte';

describe('FileCard', () => {
  afterEach(() => {
    cleanup();
  });

  it('shows the name and removes the file by its labelled button', async () => {
    setLocale('en');
    const onremove = vi.fn();
    render(FileCard, { name: 'report.pdf', onremove });

    expect(screen.getByText('report.pdf')).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: 'Remove: report.pdf' }));

    expect(onremove).toHaveBeenCalledOnce();
  });
});
