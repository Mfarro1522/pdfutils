// Typed wrappers around the generated Wails bindings.
import {
  AbortJob,
  BeginJob,
  Cancel,
  ConvertPage,
  DiscardImages,
  Externals,
  OCRLanguages,
  OCRPage,
  OpenFile,
  OpenFolder,
  Run,
  SaveImage,
  Tools,
} from '../../wailsjs/go/app/App';
import { app } from '../../wailsjs/go/models';
import { bytesToBase64 } from './base64';
import type { PagePayload } from './pdfextract';

export type ToolResult = {
  Outputs: string[];
  Info?: Record<string, unknown>;
};

export type AvailabilityInfo = {
  available: boolean;
  missing?: string;
};

export function runTool(
  toolId: string,
  inputs: string[],
  suffix: string,
  options: Record<string, unknown>,
): Promise<ToolResult> {
  return Run(toolId, { Inputs: inputs, Suffix: suffix, Options: options });
}

// The generated declaration types the payload as number[], but Wails
// actually transports []byte as a base64 string; alias the real shape.
const saveImageBinding = SaveImage as unknown as (
  input: string,
  suffix: string,
  format: string,
  index: number,
  base64: string,
) => Promise<ToolResult>;

/**
 * Saves one rendered page next to the source PDF; call per page with a
 * 1-based index. The bytes travel as base64 (Wails []byte contract).
 */
export function saveImage(
  input: string,
  suffix: string,
  format: 'png' | 'jpg',
  index: number,
  bytes: Uint8Array,
): Promise<ToolResult> {
  return saveImageBinding(input, suffix, format, index, bytesToBase64(bytes));
}

/** Deletes only the output paths created by SaveImage in this session. */
export function discardImages(paths: string[]): Promise<void> {
  return DiscardImages(paths);
}

/** Starts a page-by-page job and returns its ID. */
export function beginJob(): Promise<string> {
  return BeginJob();
}

/** Discards a job that will not reach Run. */
export function abortJob(job: string): Promise<void> {
  return AbortJob(job);
}

/** Hands one extracted page (1-based index) to a PDF → Office job. */
export function convertPage(job: string, index: number, page: PagePayload): Promise<void> {
  // The generated class types image data as number[], but Wails
  // transports []byte as a base64 string; alias the real shape.
  const binding = ConvertPage as unknown as (
    job: string,
    index: number,
    page: PagePayload,
  ) => Promise<void>;
  return binding(job, index, page);
}

/** Recognizes one rendered page (1-based index) of an OCR job. */
export function ocrPage(
  job: string,
  index: number,
  dpi: number,
  lang: string,
  bytes: Uint8Array,
): Promise<void> {
  // Same base64 transport as saveImage.
  const binding = OCRPage as unknown as (
    job: string,
    index: number,
    dpi: number,
    lang: string,
    base64: string,
  ) => Promise<void>;
  return binding(job, index, dpi, lang, bytesToBase64(bytes));
}

/** Stops the active Go operation, if any. */
export function cancelOperation(): Promise<void> {
  return Cancel();
}

/** The language packs Tesseract has installed. */
export function ocrLanguages(): Promise<string[]> {
  return OCRLanguages();
}

export async function toolsAvailability(): Promise<Record<string, AvailabilityInfo>> {
  const infos: app.ToolInfo[] = await Tools();
  return Object.fromEntries(
    infos.map((info) => [info.id, { available: info.available, missing: info.missing }]),
  );
}

export async function ghostscriptAvailable(): Promise<boolean> {
  // Tool availability cannot answer this: compress works without gs.
  const externals = await Externals();
  return externals.ghostscript;
}

export { OpenFile, OpenFolder };
