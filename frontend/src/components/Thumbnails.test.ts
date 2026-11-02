import { cleanup, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { setLocale } from '../lib/i18n/index.svelte';
import type { PickedFile } from '../lib/filesvc.svelte';
import Thumbnails from './Thumbnails.svelte';

const pdfjs = vi.hoisted(() => ({
  openPdf: vi.fn(),
  renderPageToBlob: vi.fn(),
}));
vi.mock('../lib/pdfjs', () => pdfjs);

const file: PickedFile = {
  path: 'a.pdf',
  name: 'a.pdf',
  size: 1,
  read: async () => new Uint8Array([1]),
};

describe('Thumbnails', () => {
  beforeAll(() => {
    vi.stubGlobal(
      'IntersectionObserver',
      class {
        observe(): void {}
        disconnect(): void {}
      },
    );
  });

  beforeEach(() => {
    setLocale('en');
    pdfjs.openPdf.mockReset();
    pdfjs.openPdf.mockImplementation(async () => ({
      doc: {},
      numPages: 2,
      destroy: vi.fn().mockResolvedValue(undefined),
    }));
  });

  afterEach(() => {
    cleanup();
  });

  it('opens the document once and keeps the thumbnails on screen', async () => {
    const onload = vi.fn();
    render(Thumbnails, {
      file,
      order: [1, 2],
      onreorder: () => undefined,
      onremove: () => undefined,
      onload,
    });

    await waitFor(() => expect(screen.getByText('2')).toBeInTheDocument());
    // Give a self-triggering effect the chance to reload the document.
    await new Promise((resolve) => setTimeout(resolve, 50));

    expect(pdfjs.openPdf).toHaveBeenCalledTimes(1);
    expect(onload).toHaveBeenCalledTimes(1);
    expect(screen.getByText('2')).toBeInTheDocument();
  });
});
