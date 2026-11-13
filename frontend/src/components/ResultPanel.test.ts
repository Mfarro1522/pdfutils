import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { setLocale } from '../lib/i18n/index.svelte';
import ResultPanel from './ResultPanel.svelte';

const openFileMock = vi.hoisted(() => vi.fn());
const openFolderMock = vi.hoisted(() => vi.fn());
vi.mock('../../wailsjs/go/app/App', () => ({
  AbortJob: vi.fn(),
  BeginJob: vi.fn(),
  Cancel: vi.fn(),
  ConvertPage: vi.fn(),
  Externals: vi.fn(),
  OCRLanguages: vi.fn(),
  OCRPage: vi.fn(),
  OpenFile: openFileMock,
  OpenFolder: openFolderMock,
  PickFiles: vi.fn(),
  Run: vi.fn(),
  SaveImage: vi.fn(),
  Tools: vi.fn(),
}));

describe('ResultPanel', () => {
  beforeEach(() => {
    setLocale('es');
    openFileMock.mockReset();
    openFolderMock.mockReset();
  });

  afterEach(() => {
    cleanup();
  });

  it('review: result panel reports a failed open', async () => {
    openFileMock.mockRejectedValue(new Error('E:external_failed|xdg-open exit 3'));

    render(ResultPanel, {
      result: { Outputs: ['/tmp/out.pdf'] },
      onanother: () => undefined,
    });

    await fireEvent.click(screen.getByRole('button', { name: 'Abrir archivo' }));

    await waitFor(() => expect(screen.getByRole('alert')).toBeInTheDocument());
    expect(screen.getByRole('alert').textContent).toContain(
      'El programa externo falló. Revisa que el archivo se abra bien.',
    );
    expect(screen.getByRole('alert').textContent).toContain('xdg-open exit 3');
  });
});
