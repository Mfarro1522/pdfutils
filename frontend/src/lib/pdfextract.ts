// Reads one PDF page for the Office conversion with pdf.js: the text
// with its position and font, plus the figures and the background taken
// from two renders of the page, with and without text.
import * as pdfjs from 'pdfjs-dist';
import type { PDFDocumentProxy, PDFPageProxy } from 'pdfjs-dist';
import type { TextItem, TextMarkedContent } from 'pdfjs-dist/types/src/display/api';
import { bytesToBase64 } from './base64';
import {
  captionedDrawings,
  classifyRegions,
  edgeColor,
  findRegions,
  growToInk,
  hasInkOutside,
  inkMask,
  joinConnected,
  sampleRunPaint,
  scaleBox,
  TEXT_CONTAINER,
  textCoverage,
  toHex,
  withoutRules,
  type Box,
  type OfficeFormat,
  type PixelBuffer,
} from './pageanalysis';

/** Mirrors pdfoffice.Run in Go. */
export interface RunPayload {
  text: string;
  x: number;
  y: number;
  width: number;
  size: number;
  angle?: number;
  font?: string;
  generic?: string;
  bold?: boolean;
  italic?: boolean;
  color?: string;
  hidden?: boolean;
}

/** Mirrors pdfoffice.Image in Go; data is base64. */
export interface ImagePayload {
  x: number;
  y: number;
  width: number;
  height: number;
  data: string;
}

/** Mirrors pdfoffice.Page in Go; background is base64. */
export interface PagePayload {
  width: number;
  height: number;
  runs: RunPayload[];
  images: ImagePayload[];
  background?: string;
  backgroundColor?: string;
}

/** Resolution of the renders: 144 dpi, enough for pictures on screen. */
const RENDER_SCALE = 2;
/** Caps the renders of huge pages (posters, plans). */
const MAX_RENDER_PIXELS = 16_000_000;
// Distances for the figure search, in points.
const CELL_PT = 4;
const JOIN_GAP_CELLS = 3;
const MIN_FIGURE_PT = 24;
const MIN_RULE_PT = 30;
const MAX_RULE_THICKNESS_PT = 3;
const JPEG_QUALITY = 0.9;
/** The names of bold fonts; see parseFont in Go for the abbreviations. */
const BOLD_FONT = /bold|black|heavy|demi|-medi$/i;

const WHITE = 'FFFFFF';

const TEXT_OPS = new Set<number>([
  pdfjs.OPS.showText,
  pdfjs.OPS.showSpacedText,
  pdfjs.OPS.nextLineShowText,
  pdfjs.OPS.nextLineSetSpacingShowText,
]);

/**
 * Filter for a render without text. Form fields are spared: their values
 * are not part of the page's text content, so they would be lost.
 */
export function withoutTextFilter(): (index: number, list: { fnArray: number[] }) => boolean {
  let inAnnotation = false;
  return (index, list) => {
    const op = list.fnArray[index]!;
    if (op === pdfjs.OPS.beginAnnotation) inAnnotation = true;
    if (op === pdfjs.OPS.endAnnotation) inAnnotation = false;
    return inAnnotation || !TEXT_OPS.has(op);
  };
}

interface Render {
  canvas: HTMLCanvasElement;
  context: CanvasRenderingContext2D;
  pixels: PixelBuffer;
}

async function renderPage(
  page: PDFPageProxy,
  viewport: ReturnType<PDFPageProxy['getViewport']>,
  operationsFilter?: (index: number, list: { fnArray: number[] }) => boolean,
): Promise<Render> {
  const canvas = document.createElement('canvas');
  canvas.width = Math.max(1, Math.floor(viewport.width));
  canvas.height = Math.max(1, Math.floor(viewport.height));
  const context = canvas.getContext('2d', { willReadFrequently: true });
  if (!context) {
    throw new Error('canvas not available');
  }
  await page.render({
    canvas,
    canvasContext: context,
    viewport,
    // pdf.js declares the operator list parameter with its own type.
    operationsFilter: operationsFilter as never,
  }).promise;
  const image = context.getImageData(0, 0, canvas.width, canvas.height);
  return {
    canvas,
    context,
    pixels: { data: image.data, width: canvas.width, height: canvas.height },
  };
}

function canvasBlob(canvas: HTMLCanvasElement, type: string, quality?: number): Promise<Blob> {
  return new Promise((resolve, reject) => {
    canvas.toBlob(
      (blob) => (blob ? resolve(blob) : reject(new Error('render produced no blob'))),
      type,
      quality,
    );
  });
}

/**
 * Encodes as PNG when that is about as small as JPEG, which keeps
 * diagrams crisp, and as JPEG otherwise, which keeps photos small.
 */
async function encodeCanvas(canvas: HTMLCanvasElement): Promise<string> {
  const png = await canvasBlob(canvas, 'image/png');
  const jpeg = await canvasBlob(canvas, 'image/jpeg', JPEG_QUALITY);
  const best = png.size <= jpeg.size * 1.2 ? png : jpeg;
  return bytesToBase64(new Uint8Array(await best.arrayBuffer()));
}

function cropCanvas(source: HTMLCanvasElement, box: Box): HTMLCanvasElement {
  const crop = document.createElement('canvas');
  crop.width = Math.max(1, box.x1 - box.x0);
  crop.height = Math.max(1, box.y1 - box.y0);
  const context = crop.getContext('2d');
  if (!context) {
    throw new Error('canvas not available');
  }
  context.drawImage(source, -box.x0, -box.y0);
  return crop;
}

/**
 * Crops a figure out of the full render, without the text that stays in the
 * document: the end of a line next to a drawing would show up twice.
 */
function cropWithoutText(
  full: HTMLCanvasElement,
  bare: HTMLCanvasElement,
  box: Box,
  kept: Box[],
): HTMLCanvasElement {
  const crop = cropCanvas(full, box);
  const context = crop.getContext('2d');
  if (!context) {
    throw new Error('canvas not available');
  }
  for (const run of kept) {
    const x0 = Math.max(run.x0, box.x0);
    const y0 = Math.max(run.y0, box.y0);
    const w = Math.min(run.x1, box.x1) - x0;
    const h = Math.min(run.y1, box.y1) - y0;
    if (w > 0 && h > 0) context.drawImage(bare, x0, y0, w, h, x0 - box.x0, y0 - box.y0, w, h);
  }
  return crop;
}

/** The scale of the renders for a page of the given size in points. */
export function renderScale(width: number, height: number): number {
  return Math.min(RENDER_SCALE, Math.sqrt(MAX_RENDER_PIXELS / Math.max(width * height, 1)));
}

/** What pdf.js knows about a font; see fontExtraProperties. */
interface FontInfo {
  name?: string;
  bold?: boolean;
  black?: boolean;
  italic?: boolean;
}

function fontInfo(page: PDFPageProxy, loadedName: string): FontInfo {
  // Fonts are resolved by the renders; one that failed to load leaves
  // its text with a generic font rather than failing the conversion.
  if (!page.commonObjs.has(loadedName)) return {};
  return (page.commonObjs.get(loadedName) as FontInfo | null) ?? {};
}

function isTextItem(item: TextItem | TextMarkedContent): item is TextItem {
  return 'str' in item;
}

/** A run in page points, before knowing how it was painted. */
export function placeRun(
  item: Pick<TextItem, 'str' | 'transform' | 'width'>,
  viewportTransform: number[],
): Pick<RunPayload, 'text' | 'x' | 'y' | 'width' | 'size' | 'angle'> {
  const m = pdfjs.Util.transform(viewportTransform, item.transform) as number[];
  const angle = (Math.atan2(m[1]!, m[0]!) * 180) / Math.PI;
  return {
    text: item.str,
    x: m[4]!,
    y: m[5]!,
    width: item.width,
    size: Math.hypot(m[2]!, m[3]!),
    ...(Math.abs(angle) > 0.01 ? { angle } : {}),
  };
}

/** The box a run occupies, in page points, whatever its rotation. */
export function runBox(run: Pick<RunPayload, 'x' | 'y' | 'width' | 'size' | 'angle'>): Box {
  const angle = ((run.angle ?? 0) * Math.PI) / 180;
  const cos = Math.cos(angle);
  const sin = Math.sin(angle);
  const above = run.size * 0.85;
  const below = run.size * 0.25;
  const corners: [number, number][] = [
    [0, -above],
    [run.width, -above],
    [0, below],
    [run.width, below],
  ];
  const xs = corners.map(([u, v]) => run.x + u * cos - v * sin);
  const ys = corners.map(([u, v]) => run.y + u * sin + v * cos);
  return {
    x0: Math.min(...xs),
    y0: Math.min(...ys),
    x1: Math.max(...xs),
    y1: Math.max(...ys),
  };
}

/** Extracts one page; needs a document opened with `fontInfo`. */
export async function extractPage(
  doc: PDFDocumentProxy,
  pageNumber: number,
  format: OfficeFormat,
): Promise<PagePayload> {
  const page = await doc.getPage(pageNumber);
  try {
    const points = page.getViewport({ scale: 1 });
    const scale = renderScale(points.width, points.height);
    const viewport = page.getViewport({ scale });

    const content = await page.getTextContent();
    const full = await renderPage(page, viewport);
    const bare = await renderPage(page, viewport, withoutTextFilter());

    const runs = readRuns(page, content, points.transform, full.pixels, bare.pixels, scale);
    const payload = await readGraphics(runs, full, bare, scale, points, format);
    releaseCanvas(full.canvas);
    releaseCanvas(bare.canvas);
    return payload;
  } finally {
    page.cleanup();
  }
}

function readRuns(
  page: PDFPageProxy,
  content: Awaited<ReturnType<PDFPageProxy['getTextContent']>>,
  transform: number[],
  full: PixelBuffer,
  bare: PixelBuffer,
  scale: number,
): RunPayload[] {
  const runs: RunPayload[] = [];
  for (const item of content.items) {
    if (!isTextItem(item) || item.str.trim() === '') continue;
    const placed = placeRun(item, transform);
    if (placed.size <= 0) continue;
    const font = fontInfo(page, item.fontName);
    const paint = sampleRunPaint(full, bare, scaleBox(runBox(placed), scale));
    runs.push({
      ...placed,
      font: font.name ?? '',
      generic: content.styles[item.fontName]?.fontFamily ?? '',
      bold: Boolean(font.bold || font.black),
      italic: Boolean(font.italic),
      color: paint.color,
      hidden: paint.hidden,
    });
  }
  return runs;
}

async function readGraphics(
  runs: RunPayload[],
  full: Render,
  bare: Render,
  scale: number,
  points: { width: number; height: number },
  format: OfficeFormat,
): Promise<PagePayload> {
  const { width, height } = bare.pixels;
  const pageColor = edgeColor(bare.pixels);
  const color = toHex(pageColor);
  const ink = inkMask(bare.pixels, pageColor);

  const noRules = withoutRules(
    ink,
    width,
    height,
    Math.round(MIN_RULE_PT * scale),
    Math.round(MAX_RULE_THICKNESS_PT * scale),
  );
  const texts = runs.map((run) => ({
    box: runBox(run),
    text: run.text.trim(),
    size: run.size,
    bold: BOLD_FONT.test(run.font ?? ''),
  }));
  const found = findRegions(
    noRules,
    width,
    height,
    Math.round(CELL_PT * scale),
    JOIN_GAP_CELLS,
    Math.round(MIN_FIGURE_PT * scale),
  ).map((box) => {
    const grown = growToInk(box, ink, width, height);
    // A figure inside a table must not take the whole table with it.
    return textCoverage(scaleBox(grown, 1 / scale), texts) >= TEXT_CONTAINER ? box : grown;
  });
  const regions = joinConnected(found, ink, width).map((box) => scaleBox(box, 1 / scale));
  if (format === 'docx') regions.push(...captionedDrawings(ink, width, height, scale, texts));

  const { figures, absorbed } = classifyRegions(
    regions,
    texts,
    points.width,
    points.height,
    format,
  );

  // Word pictures carry their labels, which leave the text; in slides
  // the labels stay as editable boxes over a picture without them.
  const figureBoxes = figures.map((box) => pixelBox(box, scale, width, height));
  const keptText = texts
    .filter((_, index) => !absorbed.has(index))
    .map((text) => pixelBox(text.box, scale, width, height));
  const images: ImagePayload[] = [];
  for (const [index, box] of figures.entries()) {
    const crop =
      format === 'docx'
        ? cropWithoutText(full.canvas, bare.canvas, figureBoxes[index]!, keptText)
        : cropCanvas(bare.canvas, figureBoxes[index]!);
    images.push({
      x: box.x0,
      y: box.y0,
      width: box.x1 - box.x0,
      height: box.y1 - box.y0,
      data: await encodeCanvas(crop),
    });
    releaseCanvas(crop);
  }

  const payload: PagePayload = {
    width: points.width,
    height: points.height,
    runs: runs.filter((_, index) => !absorbed.has(index)),
    images,
  };
  if (color !== WHITE) payload.backgroundColor = color;
  if (format === 'pptx' && hasInkOutside(ink, width, height, figureBoxes)) {
    // Figures move out of the background, or moving a picture on the
    // slide would reveal a copy of it underneath.
    bare.context.fillStyle = `#${color}`;
    for (const box of figureBoxes) {
      bare.context.fillRect(box.x0, box.y0, box.x1 - box.x0, box.y1 - box.y0);
    }
    payload.background = await encodeCanvas(bare.canvas);
  }
  return payload;
}

function pixelBox(box: Box, scale: number, width: number, height: number): Box {
  return {
    x0: Math.max(0, Math.floor(box.x0 * scale)),
    y0: Math.max(0, Math.floor(box.y0 * scale)),
    x1: Math.min(width, Math.ceil(box.x1 * scale)),
    y1: Math.min(height, Math.ceil(box.y1 * scale)),
  };
}

/** WebKit keeps a canvas's memory until it shrinks or is collected. */
function releaseCanvas(canvas: HTMLCanvasElement): void {
  canvas.width = 0;
  canvas.height = 0;
}
