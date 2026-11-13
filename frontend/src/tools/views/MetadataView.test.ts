import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { setLocale } from '../../lib/i18n/index.svelte';
import Tool from '../../routes/Tool.svelte';

const runMock = vi.hoisted(() => vi.fn());
vi.mock('../../../wailsjs/go/app/App', () => ({
  AbortJob: vi.fn(),
  BeginJob: vi.fn(),
  Cancel: vi.fn(),
  ConvertPage: vi.fn(),
  Externals: vi
    .fn()
    .mockResolvedValue({ ghostscript: false, libreOffice: false, tesseract: false }),
  OCRLanguages: vi.fn(),
  OCRPage: vi.fn(),
  OpenFile: vi.fn(),
  OpenFolder: vi.fn(),
  PickFiles: vi.fn(),
  Run: runMock,
  SaveImage: vi.fn(),
  Tools: vi.fn().mockResolvedValue([{ id: 'metadata', available: true }]),
}));
vi.mock('../../../wailsjs/runtime/runtime', () => ({
  OnFileDrop: vi.fn(),
  OnFileDropOff: vi.fn(),
}));

describe('MetadataView', () => {
  beforeEach(() => {
    setLocale('es');
    runMock.mockReset();
  });

  afterEach(() => {
    cleanup();
    window.location.hash = '';
  });

  it('review: metadata shows read errors', async () => {
    runMock.mockRejectedValue(new Error('E:invalid_pdf|corrupt xref'));

    render(Tool, { id: 'metadata' });
    const zone = screen.getByRole('button', { name: 'Suelta aquí tus archivos' });
    const event = new Event('drop', { bubbles: true, cancelable: true });
    Object.assign(event, {
      dataTransfer: { files: [new File(['bad'], 'broken.pdf', { type: 'application/pdf' })] },
    });
    await fireEvent(zone, event);

    const viewBtn = screen.getByRole('button', { name: 'Ver' });
    await fireEvent.click(viewBtn);

    await waitFor(() => expect(screen.getByRole('alert')).toBeInTheDocument());
    expect(screen.getByRole('alert').textContent).toContain(
      'El archivo no es un PDF válido o está dañado.',
    );
    expect(viewBtn).toBeEnabled();
  });
});
