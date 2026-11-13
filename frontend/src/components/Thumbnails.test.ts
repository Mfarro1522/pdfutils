import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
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
  id: 'file-1',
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

  it('review: thumbnails shows a translated load error', async () => {
    setLocale('es');
    const badFile: PickedFile = {
      id: 'file-bad',
      path: 'secret.pdf',
      name: 'secret.pdf',
      size: 1,
      read: async () => {
        throw new Error('E:encrypted|wrong password');
      },
    };
    render(Thumbnails, {
      file: badFile,
      order: [1],
      onreorder: () => undefined,
      onremove: () => undefined,
    });

    await waitFor(() => expect(screen.getByRole('alert')).toBeInTheDocument());
    expect(screen.getByRole('alert').textContent).toContain(
      'El archivo está protegido con contraseña. Desbloquéalo primero.',
    );
  });

  it('review: thumbnails move buttons reorder pages', async () => {
    const onreorder = vi.fn();
    let order = [1, 2, 3];
    const handleReorder = (from: number, to: number): void => {
      onreorder(from, to);
      const next = [...order];
      const [moved] = next.splice(from, 1);
      next.splice(to, 0, moved);
      order = next;
      void view.rerender({
        file,
        order,
        onreorder: handleReorder,
        onremove: () => undefined,
      });
    };
    const view = render(Thumbnails, {
      file,
      order,
      onreorder: handleReorder,
      onremove: () => undefined,
    });

    await waitFor(() => expect(screen.getByText('3')).toBeInTheDocument());
    const moveAfter1 = screen.getByRole('button', { name: 'Move after: Page 1' });
    moveAfter1.focus();
    await fireEvent.click(moveAfter1);

    expect(onreorder).toHaveBeenCalledWith(0, 1);
    expect(order).toEqual([2, 1, 3]);
    await waitFor(() => {
      const focused = document.activeElement as HTMLElement | null;
      expect(focused?.dataset.page).toBe('1');
    });
  });

  it('review: thumbnails move buttons are disabled at the ends', async () => {
    render(Thumbnails, {
      file,
      order: [1, 2, 3],
      onreorder: () => undefined,
      onremove: () => undefined,
    });

    await waitFor(() => expect(screen.getByText('3')).toBeInTheDocument());
    expect(screen.getByRole('button', { name: 'Move before: Page 1' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Move after: Page 1' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Move before: Page 2' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Move after: Page 2' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Move before: Page 3' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Move after: Page 3' })).toBeDisabled();
  });
});
