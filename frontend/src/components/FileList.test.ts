import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import type { PickedFile } from '../lib/filesvc.svelte';
import { setLocale } from '../lib/i18n/index.svelte';
import FileList from './FileList.svelte';

describe('FileList', () => {
  afterEach(() => {
    cleanup();
  });

  it('review: FileList renders the same path twice', () => {
    setLocale('en');
    const files: PickedFile[] = [
      {
        id: 'f-1',
        path: '/tmp/dup.pdf',
        name: 'dup.pdf',
        size: 10,
        read: async () => new Uint8Array(),
      },
      {
        id: 'f-2',
        path: '/tmp/dup.pdf',
        name: 'dup.pdf',
        size: 10,
        read: async () => new Uint8Array(),
      },
    ];

    render(FileList, { files, onremove: () => undefined, onclear: () => undefined });

    expect(screen.getAllByText('dup.pdf')).toHaveLength(2);
    expect(screen.getAllByRole('button', { name: 'Remove: dup.pdf' })).toHaveLength(2);
  });
});
