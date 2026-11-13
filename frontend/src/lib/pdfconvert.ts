// The page-by-page flows between pdf.js and Go: the frontend renders one
// page, hands it over and moves on, so its memory stays flat however
// long the document is.
import { codedError, UserError } from './errors';
import type { PickedFile } from './filesvc.svelte';
import { t } from './i18n/index.svelte';
import type { OfficeFormat } from './pageanalysis';
import { MIN_PAGE_TEXT } from './pageanalysis';
import { extractPage } from './pdfextract';
import { isPasswordError, openPdf, renderPageToBlob, type LoadedPdf } from './pdfjs';
import { abortJob, beginJob, convertPage, ocrPage, runTool, type ToolResult } from './run';

export type Progress = (done: number, total: number) => void;

/** Resolution for OCR: what Tesseract documents as its best input. */
const OCR_DPI = 300;
/** Caps the renders of huge pages: A3 at 300 dpi is about 17 MP. */
const MAX_OCR_PIXELS = 40_000_000;

function checkAborted(signal?: AbortSignal): void {
  if (signal?.aborted) {
    throw codedError('cancelled', 'cancelled');
  }
}

async function open(file: PickedFile, fontInfo: boolean): Promise<LoadedPdf> {
  try {
    return await openPdf(await file.read(), { fontInfo });
  } catch (err) {
    if (isPasswordError(err)) {
      throw codedError('encrypted', err instanceof Error ? err.message : '');
    }
    throw err;
  }
}

/** Converts a PDF into an editable Word or PowerPoint file. */
export async function pdfToOffice(
  file: PickedFile,
  format: OfficeFormat,
  suffix: string,
  onProgress: Progress,
  signal?: AbortSignal,
): Promise<ToolResult> {
  checkAborted(signal);
  const opened = await open(file, true);
  let job = '';
  try {
    checkAborted(signal);
    job = await beginJob();
    for (let page = 1; page <= opened.numPages; page++) {
      checkAborted(signal);
      onProgress(page - 1, opened.numPages);
      await convertPage(job, page, await extractPage(opened.doc, page, format));
    }
    checkAborted(signal);
    onProgress(opened.numPages, opened.numPages);
    // Run ends the job on its own, whatever the outcome.
    const finished = job;
    job = '';
    return await runTool('pdfoffice', [file.path], suffix, { job: finished, format });
  } finally {
    if (job) await abortJob(job);
    await opened.destroy();
  }
}

/** The DPI to render a page of the given size in points for OCR. */
export function ocrDpi(width: number, height: number): number {
  const pixelsAtBest = ((width * OCR_DPI) / 72) * ((height * OCR_DPI) / 72);
  if (pixelsAtBest <= MAX_OCR_PIXELS) return OCR_DPI;
  return Math.floor(OCR_DPI * Math.sqrt(MAX_OCR_PIXELS / pixelsAtBest));
}

async function pagesWithoutText(opened: LoadedPdf, signal?: AbortSignal): Promise<number[]> {
  const pending: number[] = [];
  for (let number = 1; number <= opened.numPages; number++) {
    checkAborted(signal);
    const page = await opened.doc.getPage(number);
    const content = await page.getTextContent();
    let chars = 0;
    for (const item of content.items) {
      if ('str' in item) chars += item.str.replace(/\s/g, '').length;
    }
    if (chars < MIN_PAGE_TEXT) pending.push(number);
    page.cleanup();
  }
  return pending;
}

/**
 * Adds a text layer to the pages of a PDF that have no text. Pages that
 * already have it stay as they are, keeping their vector quality.
 */
export async function ocrPdf(
  file: PickedFile,
  lang: string,
  suffix: string,
  onProgress: Progress,
  signal?: AbortSignal,
): Promise<ToolResult> {
  checkAborted(signal);
  const opened = await open(file, false);
  let job = '';
  try {
    const pending = await pagesWithoutText(opened, signal);
    if (pending.length === 0) throw new UserError(t('tools.ocr.alreadyHasText'));

    checkAborted(signal);
    job = await beginJob();
    for (const [index, number] of pending.entries()) {
      checkAborted(signal);
      onProgress(index, pending.length);
      const page = await opened.doc.getPage(number);
      const size = page.getViewport({ scale: 1 });
      const dpi = ocrDpi(size.width, size.height);
      const blob = await renderPageToBlob(opened.doc, number, dpi / 72, 'image/jpeg');
      await ocrPage(job, number, dpi, lang, new Uint8Array(await blob.arrayBuffer()));
      page.cleanup();
    }
    checkAborted(signal);
    onProgress(pending.length, pending.length);
    const finished = job;
    job = '';
    return await runTool('ocr', [file.path], suffix, {
      job: finished,
      pages: opened.numPages,
      lang,
    });
  } finally {
    if (job) await abortJob(job);
    await opened.destroy();
  }
}
