import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { setLocale } from '../../lib/i18n/index.svelte';
import ImagesView from './ImagesView.svelte';

const saveImageMock = vi.hoisted(() => vi.fn());
const discardImagesMock = vi.hoisted(() => vi.fn());

vi.mock('../../../wailsjs/go/app/App', () => ({
  AbortJob: vi.fn(),
  BeginJob: vi.fn(),
  Cancel: vi.fn(),
  ConvertPage: vi.fn(),
  DiscardImages: discardImagesMock,
  Externals: vi.fn(),
  OCRLanguages: vi.fn(),
  OCRPage: vi.fn(),
  OpenFile: vi.fn(),
  OpenFolder: vi.fn(),
  PickFiles: vi.fn(),
  Run: vi.fn(),
  SaveImage: saveImageMock,
  Tools: vi.fn(),
}));
vi.mock('../../../wailsjs/runtime/runtime', () => ({
  OnFileDrop: vi.fn(),
  OnFileDropOff: vi.fn(),
}));

const pdfjsMock = vi.hoisted(() => ({
  openPdf: vi.fn(),
  renderPageToBlob: vi.fn(),
}));
vi.mock('../../lib/pdfjs', () => pdfjsMock);

describe('ImagesView', () => {
  beforeEach(() => {
    saveImageMock.mockReset();
    discardImagesMock.mockReset();
    pdfjsMock.openPdf.mockReset();
    pdfjsMock.renderPageToBlob.mockReset();
  });

  afterEach(() => {
    cleanup();
  });

  it('review: images clears files on direction change', async () => {
    setLocale('en');
    render(ImagesView, { run: async () => undefined });
    const zone = screen.getByRole('button', { name: 'Drop your files here' });

    const event = new Event('drop', { bubbles: true, cancelable: true });
    Object.assign(event, {
      dataTransfer: { files: [new File(['img'], 'photo.png', { type: 'image/png' })] },
    });
    await fireEvent(zone, event);

    expect(screen.getByText('photo.png')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Convert' })).toBeEnabled();

    await fireEvent.click(screen.getByLabelText('PDF → images'));

    expect(screen.queryByText('photo.png')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Convert' })).toBeDisabled();
  });

  it('cancel: images discards saved pages', async () => {
    setLocale('en');
    const controller = new AbortController();
    const destroyMock = vi.fn().mockResolvedValue(undefined);

    pdfjsMock.openPdf.mockResolvedValue({
      doc: {},
      numPages: 4,
      destroy: destroyMock,
    });
    const fakeBlob = {
      arrayBuffer: async () => new Uint8Array([1, 2, 3]).buffer,
    } as unknown as Blob;
    pdfjsMock.renderPageToBlob.mockResolvedValue(fakeBlob);

    saveImageMock.mockImplementation((_input, _suffix, _format, page: number) => {
      if (page === 1) {
        return Promise.resolve({ Outputs: ['/tmp/doc_images_1.png'] });
      }
      if (page === 2) {
        controller.abort();
        return Promise.resolve({ Outputs: ['/tmp/doc_images_2.png'] });
      }
      return Promise.resolve({ Outputs: [`/tmp/doc_images_${page}.png`] });
    });
    discardImagesMock.mockResolvedValue(undefined);

    let operationPromise!: Promise<unknown>;
    const runMock = vi.fn().mockImplementation((fn: (signal: AbortSignal) => Promise<unknown>) => {
      operationPromise = fn(controller.signal);
      return operationPromise.catch(() => undefined);
    });

    render(ImagesView, { run: runMock });

    await fireEvent.click(screen.getByLabelText('PDF → images'));

    const zone = screen.getByRole('button', { name: 'Drop your files here' });
    const file = new File(['%PDF-1.4 dummy'], 'doc.pdf', { type: 'application/pdf' });
    file.arrayBuffer = async () => new Uint8Array([1, 2, 3]).buffer;

    const dropEvent = new Event('drop', { bubbles: true, cancelable: true });
    Object.assign(dropEvent, {
      dataTransfer: { files: [file] },
    });
    await fireEvent(zone, dropEvent);

    const convertBtn = screen.getByRole('button', { name: 'Convert' });
    expect(convertBtn).toBeEnabled();
    await fireEvent.click(convertBtn);

    await expect(operationPromise).rejects.toThrow(/E:cancelled\|/);

    expect(saveImageMock).toHaveBeenCalledTimes(2);
    expect(discardImagesMock).toHaveBeenCalledTimes(1);
    expect(discardImagesMock).toHaveBeenCalledWith([
      '/tmp/doc_images_1.png',
      '/tmp/doc_images_2.png',
    ]);
    expect(destroyMock).toHaveBeenCalledTimes(1);
  });
});
