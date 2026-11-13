// pdf.js setup: the worker is bundled by Vite and served by the Wails
// asset server, so rendering stays fully local.
import * as pdfjs from 'pdfjs-dist';
import type { PDFDocumentProxy } from 'pdfjs-dist';
import workerUrl from 'pdfjs-dist/build/pdf.worker.min.mjs?url';

pdfjs.GlobalWorkerOptions.workerSrc = workerUrl;

export type { PDFDocumentProxy };

/** An opened document plus the handle needed to release it. */
export interface LoadedPdf {
  doc: PDFDocumentProxy;
  numPages: number;
  /** Releases the worker and all document resources. */
  destroy: () => Promise<void>;
}

/**
 * Opens a document. `fontInfo` keeps each font's real name, which the
 * Office conversion needs and thumbnails would only pay memory for.
 */
export async function openPdf(
  bytes: Uint8Array,
  { fontInfo = false }: { fontInfo?: boolean } = {},
): Promise<LoadedPdf> {
  // pdf.js transfers this buffer to its worker; callers hand over a fresh buffer.
  const task = pdfjs.getDocument({ data: bytes, fontExtraProperties: fontInfo });
  const doc = await task.promise;
  return {
    doc,
    numPages: doc.numPages,
    destroy: () => task.destroy(),
  };
}

/** True if pdf.js refused to open a document for lack of a password. */
export function isPasswordError(err: unknown): boolean {
  return err instanceof Error && err.name === 'PasswordException';
}

export async function renderPageToBlob(
  doc: PDFDocumentProxy,
  pageNumber: number,
  scale: number,
  type: 'image/png' | 'image/jpeg',
): Promise<Blob> {
  const page = await doc.getPage(pageNumber);
  const viewport = page.getViewport({ scale });
  const canvas = document.createElement('canvas');
  canvas.width = Math.max(1, Math.floor(viewport.width));
  canvas.height = Math.max(1, Math.floor(viewport.height));
  const context = canvas.getContext('2d');
  if (!context) {
    throw new Error('canvas not available');
  }
  if (type === 'image/jpeg') {
    context.fillStyle = '#ffffff';
    context.fillRect(0, 0, canvas.width, canvas.height);
  }
  await page.render({ canvas, canvasContext: context, viewport }).promise;
  return await new Promise<Blob>((resolve, reject) => {
    canvas.toBlob(
      (blob) => (blob ? resolve(blob) : reject(new Error('render produced no blob'))),
      type,
      type === 'image/jpeg' ? 0.92 : undefined,
    );
  });
}
