import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { PickedFile } from './filesvc.svelte';
import { pdfToOffice } from './pdfconvert';

const beginJobMock = vi.hoisted(() => vi.fn().mockResolvedValue('job-1'));
const abortJobMock = vi.hoisted(() => vi.fn().mockResolvedValue(undefined));
const convertPageMock = vi.hoisted(() => vi.fn());
const runMock = vi.hoisted(() => vi.fn());

vi.mock('../../wailsjs/go/app/App', () => ({
  AbortJob: abortJobMock,
  BeginJob: beginJobMock,
  Cancel: vi.fn(),
  ConvertPage: convertPageMock,
  Externals: vi.fn(),
  OCRLanguages: vi.fn(),
  OCRPage: vi.fn(),
  OpenFile: vi.fn(),
  OpenFolder: vi.fn(),
  PickFiles: vi.fn(),
  Run: runMock,
  SaveImage: vi.fn(),
  Tools: vi.fn(),
}));

const destroyMock = vi.hoisted(() => vi.fn().mockResolvedValue(undefined));
vi.mock('./pdfjs', () => ({
  openPdf: vi.fn().mockResolvedValue({
    numPages: 4,
    doc: {},
    destroy: destroyMock,
  }),
  renderPageToBlob: vi.fn(),
  isPasswordError: () => false,
}));

vi.mock('./pdfextract', () => ({
  extractPage: vi.fn().mockResolvedValue({ Width: 612, Height: 792, Runs: [] }),
}));

describe('pdfconvert', () => {
  beforeEach(() => {
    beginJobMock.mockClear();
    abortJobMock.mockClear();
    convertPageMock.mockReset();
    runMock.mockReset();
    destroyMock.mockClear();
  });

  it('review: page loop stops after cancel', async () => {
    const controller = new AbortController();
    convertPageMock.mockImplementation(async () => {
      controller.abort();
    });

    const file: PickedFile = {
      id: 'f-1',
      path: '/tmp/doc.pdf',
      name: 'doc.pdf',
      size: 100,
      read: async () => new Uint8Array([1, 2, 3]),
    };

    await expect(
      pdfToOffice(file, 'docx', 'conv', () => undefined, controller.signal),
    ).rejects.toThrow('E:cancelled|');

    expect(convertPageMock).toHaveBeenCalledTimes(1);
    expect(runMock).not.toHaveBeenCalled();
    expect(abortJobMock).toHaveBeenCalledWith('job-1');
    expect(destroyMock).toHaveBeenCalledTimes(1);
  });
});
