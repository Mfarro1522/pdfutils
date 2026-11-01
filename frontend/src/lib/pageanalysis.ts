// Pixel analysis of a rendered PDF page. A PDF does not say where its
// figures are or what color its text has in any simple way, but the page
// can be drawn twice, with and without text: everything left in the bare
// render is graphics, and whatever differs between both renders is text.

export interface PixelBuffer {
  data: Uint8ClampedArray;
  width: number;
  height: number;
}

/** A pixel or point box; x1 and y1 are exclusive. */
export interface Box {
  x0: number;
  y0: number;
  x1: number;
  y1: number;
}

export type Rgb = [number, number, number];

/** Per-channel difference under which two pixels count as the same. */
const SAME_COLOR = 24;
/** Quantization bits used to find the most common color on the edges. */
const EDGE_BITS = 4;

/** The page color: the most common one along the edges of the render. */
export function edgeColor({ data, width, height }: PixelBuffer): Rgb {
  const votes = new Map<number, { count: number; sum: Rgb }>();
  const add = (x: number, y: number): void => {
    const i = (y * width + x) * 4;
    const r = data[i]!;
    const g = data[i + 1]!;
    const b = data[i + 2]!;
    const key =
      ((r >> EDGE_BITS) << (2 * (8 - EDGE_BITS))) |
      ((g >> EDGE_BITS) << (8 - EDGE_BITS)) |
      (b >> EDGE_BITS);
    const vote = votes.get(key) ?? { count: 0, sum: [0, 0, 0] };
    vote.count++;
    vote.sum[0] += r;
    vote.sum[1] += g;
    vote.sum[2] += b;
    votes.set(key, vote);
  };
  for (let x = 0; x < width; x++) {
    add(x, 0);
    add(x, height - 1);
  }
  for (let y = 0; y < height; y++) {
    add(0, y);
    add(width - 1, y);
  }

  let best = { count: 0, sum: [255, 255, 255] as Rgb };
  for (const vote of votes.values()) {
    if (vote.count > best.count) best = vote;
  }
  const n = Math.max(best.count, 1);
  return [Math.round(best.sum[0] / n), Math.round(best.sum[1] / n), Math.round(best.sum[2] / n)];
}

/** Marks with 1 every pixel that differs from the page color. */
export function inkMask({ data, width, height }: PixelBuffer, page: Rgb): Uint8Array {
  const ink = new Uint8Array(width * height);
  for (let i = 0, p = 0; p < ink.length; i += 4, p++) {
    if (
      Math.abs(data[i]! - page[0]) > SAME_COLOR ||
      Math.abs(data[i + 1]! - page[1]) > SAME_COLOR ||
      Math.abs(data[i + 2]! - page[2]) > SAME_COLOR
    ) {
      ink[p] = 1;
    }
  }
  return ink;
}

/**
 * Removes long thin lines: table rules, underlines, frames. They connect
 * things that are not one figure, and a table must stay editable text
 * instead of becoming a picture. Filled shapes are spared by their
 * thickness, and curves because they never run straight for long.
 */
export function withoutRules(
  ink: Uint8Array,
  width: number,
  height: number,
  minLength: number,
  maxThickness: number,
): Uint8Array {
  const out = ink.slice();
  const thicknessAt = (x: number, y: number, dx: number, dy: number): number => {
    let t = 1;
    for (
      let cx = x + dx, cy = y + dy;
      cx >= 0 && cy >= 0 && cx < width && cy < height && ink[cy * width + cx];
      cx += dx, cy += dy
    ) {
      t++;
      if (t > maxThickness) return t;
    }
    for (
      let cx = x - dx, cy = y - dy;
      cx >= 0 && cy >= 0 && cx < width && cy < height && ink[cy * width + cx];
      cx -= dx, cy -= dy
    ) {
      t++;
      if (t > maxThickness) return t;
    }
    return t;
  };
  // A run is a rule if it is thin at several points along its length.
  const isThin = (at: (fraction: number) => [number, number], dx: number, dy: number): boolean =>
    [0.25, 0.5, 0.75].every((fraction) => {
      const [x, y] = at(fraction);
      return thicknessAt(x, y, dx, dy) <= maxThickness;
    });

  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width;) {
      if (!ink[y * width + x]) {
        x++;
        continue;
      }
      let end = x;
      while (end < width && ink[y * width + end]) end++;
      const start = x;
      const length = end - start;
      if (length >= minLength && isThin((f) => [start + Math.floor(length * f), y], 0, 1)) {
        out.fill(0, y * width + start, y * width + end);
      }
      x = end;
    }
  }
  for (let x = 0; x < width; x++) {
    for (let y = 0; y < height;) {
      if (!ink[y * width + x]) {
        y++;
        continue;
      }
      let end = y;
      while (end < height && ink[end * width + x]) end++;
      const start = y;
      const length = end - start;
      if (length >= minLength && isThin((f) => [x, start + Math.floor(length * f)], 1, 0)) {
        for (let row = start; row < end; row++) out[row * width + x] = 0;
      }
      y = end;
    }
  }
  return out;
}

/**
 * Finds groups of ink: cells of `cell` pixels are marked if they hold
 * ink and joined if they are within `gap` cells, so the bars of a chart
 * become one region. Regions under `minSize` pixels are dropped.
 */
export function findRegions(
  ink: Uint8Array,
  width: number,
  height: number,
  cell: number,
  gap: number,
  minSize: number,
): Box[] {
  const cols = Math.ceil(width / cell);
  const rows = Math.ceil(height / cell);
  const grid = new Uint8Array(cols * rows);
  for (let y = 0; y < height; y++) {
    const row = Math.floor(y / cell);
    for (let x = 0; x < width; x++) {
      if (ink[y * width + x]) grid[row * cols + Math.floor(x / cell)] = 1;
    }
  }

  const seen = new Uint8Array(cols * rows);
  const regions: Box[] = [];
  for (let start = 0; start < grid.length; start++) {
    if (!grid[start] || seen[start]) continue;
    seen[start] = 1;
    const stack = [start];
    const box: Box = { x0: cols, y0: rows, x1: 0, y1: 0 };
    while (stack.length) {
      const current = stack.pop()!;
      const cx = current % cols;
      const cy = Math.floor(current / cols);
      box.x0 = Math.min(box.x0, cx);
      box.y0 = Math.min(box.y0, cy);
      box.x1 = Math.max(box.x1, cx + 1);
      box.y1 = Math.max(box.y1, cy + 1);
      for (let ny = Math.max(0, cy - gap); ny <= Math.min(rows - 1, cy + gap); ny++) {
        for (let nx = Math.max(0, cx - gap); nx <= Math.min(cols - 1, cx + gap); nx++) {
          const next = ny * cols + nx;
          if (grid[next] && !seen[next]) {
            seen[next] = 1;
            stack.push(next);
          }
        }
      }
    }
    const pixels = tightBox(ink, width, height, {
      x0: box.x0 * cell,
      y0: box.y0 * cell,
      x1: Math.min(box.x1 * cell, width),
      y1: Math.min(box.y1 * cell, height),
    });
    if (pixels.x1 - pixels.x0 >= minSize && pixels.y1 - pixels.y0 >= minSize) {
      regions.push(pixels);
    }
  }
  return mergeOverlapping(regions);
}

function tightBox(ink: Uint8Array, width: number, height: number, box: Box): Box {
  const out: Box = { x0: width, y0: height, x1: 0, y1: 0 };
  for (let y = box.y0; y < box.y1; y++) {
    for (let x = box.x0; x < box.x1; x++) {
      if (!ink[y * width + x]) continue;
      out.x0 = Math.min(out.x0, x);
      out.y0 = Math.min(out.y0, y);
      out.x1 = Math.max(out.x1, x + 1);
      out.y1 = Math.max(out.y1, y + 1);
    }
  }
  return out;
}

function overlap(a: Box, b: Box): boolean {
  return a.x0 < b.x1 && b.x0 < a.x1 && a.y0 < b.y1 && b.y0 < a.y1;
}

function mergeWhile(regions: Box[], related: (a: Box, b: Box) => boolean): Box[] {
  const merged = regions.slice();
  for (let i = 0; i < merged.length; i++) {
    for (let j = i + 1; j < merged.length; j++) {
      const a = merged[i]!;
      const b = merged[j]!;
      if (related(a, b)) {
        merged[i] = unionBox(a, b);
        merged.splice(j, 1);
        // The grown box may now touch one that was already checked.
        j = i;
      }
    }
  }
  return merged;
}

function mergeOverlapping(regions: Box[]): Box[] {
  return mergeWhile(regions, overlap);
}

/**
 * Joins the regions linked by an unbroken straight stroke, as the long
 * sides of a shape whose short ones became separate regions once the rules
 * were gone. Each one alone would be a piece of the drawing.
 */
export function joinConnected(regions: Box[], ink: Uint8Array, width: number): Box[] {
  return mergeWhile(regions, (a, b) => overlap(a, b) || linkedByStroke(a, b, ink, width));
}

function linkedByStroke(a: Box, b: Box, ink: Uint8Array, width: number): boolean {
  const [left, right] = a.x0 <= b.x0 ? [a, b] : [b, a];
  for (let y = Math.max(a.y0, b.y0); y < Math.min(a.y1, b.y1); y++) {
    let x = left.x1;
    while (x < right.x0 && ink[y * width + x]) x++;
    if (x >= right.x0) return true;
  }
  const [top, bottom] = a.y0 <= b.y0 ? [a, b] : [b, a];
  for (let x = Math.max(a.x0, b.x0); x < Math.min(a.x1, b.x1); x++) {
    let y = top.y1;
    while (y < bottom.y0 && ink[y * width + x]) y++;
    if (y >= bottom.y0) return true;
  }
  return false;
}

/**
 * Grows a region over the ink touching it. Rules were removed to find
 * the region, but a chart's axes and a picture's frame belong to it.
 */
export function growToInk(box: Box, ink: Uint8Array, width: number, height: number): Box {
  const out = { ...box };
  const rowHasInk = (y: number): boolean => {
    for (let x = out.x0; x < out.x1; x++) if (ink[y * width + x]) return true;
    return false;
  };
  const columnHasInk = (x: number): boolean => {
    for (let y = out.y0; y < out.y1; y++) if (ink[y * width + x]) return true;
    return false;
  };
  for (let moved = true; moved;) {
    moved = false;
    if (out.y0 > 0 && rowHasInk(out.y0 - 1)) {
      out.y0--;
      moved = true;
    }
    if (out.y1 < height && rowHasInk(out.y1)) {
      out.y1++;
      moved = true;
    }
    if (out.x0 > 0 && columnHasInk(out.x0 - 1)) {
      out.x0--;
      moved = true;
    }
    if (out.x1 < width && columnHasInk(out.x1)) {
      out.x1++;
      moved = true;
    }
  }
  return out;
}

/** True if there is ink outside every one of the given boxes. */
export function hasInkOutside(ink: Uint8Array, width: number, height: number, boxes: Box[]) {
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width; x++) {
      if (!ink[y * width + x]) continue;
      if (!boxes.some((b) => x >= b.x0 && x < b.x1 && y >= b.y0 && y < b.y1)) return true;
    }
  }
  return false;
}

export interface RunPaint {
  /** RRGGBB, or '' for black. */
  color: string;
  /** The run paints nothing: an OCR layer, or covered text. */
  hidden: boolean;
}

/**
 * Finds how a text run was painted by comparing both renders inside its
 * box. The pixel that changed the most is the solid core of a glyph; the
 * others are antialiased blends with whatever is behind the text.
 */
export function sampleRunPaint(full: PixelBuffer, bare: PixelBuffer, box: Box): RunPaint {
  const { width, height } = full;
  const x0 = clamp(Math.floor(box.x0), 0, width);
  const x1 = clamp(Math.ceil(box.x1), 0, width);
  const y0 = clamp(Math.floor(box.y0), 0, height);
  const y1 = clamp(Math.ceil(box.y1), 0, height);

  let strongest = -1;
  let bestIndex = -1;
  for (let y = y0; y < y1; y++) {
    for (let x = x0; x < x1; x++) {
      const i = (y * width + x) * 4;
      const change = Math.max(
        Math.abs(full.data[i]! - bare.data[i]!),
        Math.abs(full.data[i + 1]! - bare.data[i + 1]!),
        Math.abs(full.data[i + 2]! - bare.data[i + 2]!),
      );
      if (change > strongest) {
        strongest = change;
        bestIndex = i;
      }
    }
  }
  if (bestIndex < 0 || strongest <= SAME_COLOR) {
    return { color: '', hidden: true };
  }
  return {
    color: textColor([full.data[bestIndex]!, full.data[bestIndex + 1]!, full.data[bestIndex + 2]!]),
    hidden: false,
  };
}

function clamp(value: number, low: number, high: number): number {
  return Math.min(Math.max(value, low), high);
}

export function toHex([r, g, b]: Rgb): string {
  const part = (v: number): string => v.toString(16).padStart(2, '0');
  return `${part(r)}${part(g)}${part(b)}`.toUpperCase();
}

/** Near-black antialiasing noise is plain black: no color to store. */
function textColor(rgb: Rgb): string {
  return rgb.every((channel) => channel < 48) ? '' : toHex(rgb);
}

export type OfficeFormat = 'docx' | 'pptx';

/** A text run: the box it occupies on the page, its text and font. */
export interface TextBox {
  box: Box;
  text: string;
  size: number;
  bold?: boolean;
}

export interface PageRegions {
  /** The regions that become pictures in the output. */
  figures: Box[];
  /** Indexes of the runs absorbed by a figure, gone from the text. */
  absorbed: Set<number>;
}

/** Fraction of the page above which a region is the page's background. */
const BACKGROUND_COVER = 0.7;
/** Fraction of a region covered by text above which it just holds text. */
export const TEXT_CONTAINER = 0.25;
/** Characters on a page above which it counts as having real text. */
export const MIN_PAGE_TEXT = 20;
/** Above this, a slide's figures are decoration: moving them is useless. */
const MAX_SLIDE_FIGURES = 24;

/** Longest line, in characters, that can be the label of a figure. */
const MAX_LABEL_CHARS = 40;
/** How close a label has to be to its figure, in points. */
const LABEL_REACH_PT = 30;
/**
 * Smallest size taken as a page's body text when judging if a line stands
 * out. On a page that is mostly a drawing, the most common size is the one
 * of the drawing's own labels, which would make the larger ones look like
 * titles.
 */
const MIN_BODY_PT = 9;
// Pieces of a captioned drawing: cells and gap as in the search for figures,
// smaller pieces, since the caption already says what they are.
const PIECE_CELL_PT = 4;
const PIECE_GAP_CELLS = 3;
const MIN_PIECE_PT = 5;
const MIN_DRAWING_PT = 24;
/** "Figure 3", "Tabla 2": it talks about a figure, but it is text to keep. */
const CAPTION =
  /^(fig(ure|ura)?|tab(le|la)|cuadro|gr[aá]fico|chart|imagen|image|ilustraci[oó]n|esquema|mapa)\.?\s*\d/i;
/**
 * The caption of a drawing: "Figure 3: ..." or a bare "Figura 3" over its
 * title. "Figure 3 shows..." is a sentence, and tables stay as text.
 */
const DRAWING_CAPTION =
  /^(fig(ure|ura)?|gr[aá]fico|chart|imagen|image|ilustraci[oó]n|esquema|diagrama?|mapa)\.?\s*\d+[a-z]?(\s*[:.\-–—]\s*\S.*)?$/i;
const LIST_ITEM = /^[•·▪◦‣●○■□–—*-]\s/;
/** A label names something; a line ending like this says something. */
const SENTENCE_END = /[.:;,?!]$/;

/** Fraction of a box covered by the given text. */
export function textCoverage(region: Box, texts: TextBox[]): number {
  const area = boxArea(region);
  if (area <= 0) return 0;
  const covered = texts.reduce(
    (sum, text) => (centerInside(text.box, region) ? sum + boxArea(text.box) : sum),
    0,
  );
  return covered / area;
}

function textHeight(text: TextBox): number {
  return text.box.y1 - text.box.y0;
}

/** The most common font size of a page, weighted by characters. */
function dominantSize(texts: TextBox[]): number {
  const votes = new Map<number, number>();
  for (const text of texts) {
    const key = Math.round(text.size);
    votes.set(key, (votes.get(key) ?? 0) + text.text.length);
  }
  let best = 0;
  let bestVotes = 0;
  for (const [size, count] of votes) {
    if (count > bestVotes) {
      best = size;
      bestVotes = count;
    }
  }
  return best;
}

/** The runs of each visual line, by their position in `texts`. */
function groupLines(texts: TextBox[]): number[][] {
  const order = texts.map((_, index) => index);
  const middle = (i: number): number => (texts[i]!.box.y0 + texts[i]!.box.y1) / 2;
  order.sort((a, b) => middle(a) - middle(b) || texts[a]!.box.x0 - texts[b]!.box.x0);

  const lines: number[][] = [];
  for (const index of order) {
    const line = lines.find((candidate) =>
      candidate.some((other) => {
        const near = Math.abs(middle(other) - middle(index));
        const gap = Math.max(
          texts[index]!.box.x0 - texts[other]!.box.x1,
          texts[other]!.box.x0 - texts[index]!.box.x1,
        );
        const height = Math.min(textHeight(texts[other]!), textHeight(texts[index]!));
        return near < height / 2 && gap < 2 * height;
      }),
    );
    if (line) line.push(index);
    else lines.push([index]);
  }
  return lines;
}

/**
 * Tells which runs may be the labels of a figure (axis values, legends,
 * callouts) and not text of the document: alone on a short line that is
 * not a sentence, a caption or a list item, no more prominent than the rest
 * of the page, and not the tail of a paragraph, which shows as a long line
 * right next to it.
 */
function labelRuns(texts: TextBox[]): boolean[] {
  const body = Math.max(dominantSize(texts), MIN_BODY_PT);
  const lines = groupLines(texts);
  const lineChars = lines.map((line) =>
    line.reduce((sum, index) => sum + texts[index]!.text.length + 1, 0),
  );
  const isLabel = texts.map(() => false);
  lines.forEach((line, n) => {
    if (lineChars[n]! > MAX_LABEL_CHARS) return;
    const head = texts[line[0]!]!;
    const last = texts[line[line.length - 1]!]!;
    if (CAPTION.test(head.text) || LIST_ITEM.test(head.text) || SENTENCE_END.test(last.text)) {
      return;
    }
    if (head.size > 1.1 * body || line.some((index) => texts[index]!.bold)) return;
    const nextToLong = lines.some((other, m) => {
      if (lineChars[m]! <= MAX_LABEL_CHARS) return false;
      const box = texts[other[0]!]!.box;
      const reach = 1.7 * textHeight(head);
      return Math.abs(box.y0 - head.box.y0) < reach;
    });
    if (nextToLong) return;
    for (const index of line) isLabel[index] = true;
  });
  return isLabel;
}

/** A visual line of text, in reading order. */
interface TextLine {
  box: Box;
  text: string;
  /** Too long or too large to belong to a drawing. */
  running: boolean;
}

function textLines(texts: TextBox[]): TextLine[] {
  const body = Math.max(dominantSize(texts), MIN_BODY_PT);
  return groupLines(texts).map((line) => {
    const runs = line.map((index) => texts[index]!).sort((a, b) => a.box.x0 - b.box.x0);
    const text = runs.map((run) => run.text).join(' ');
    return {
      box: runs.map((run) => run.box).reduce(unionBox),
      text,
      running: text.length > MAX_LABEL_CHARS || runs[0]!.size > 1.1 * body,
    };
  });
}

/** The space next to a caption, up to the nearest text that is no part of a drawing. */
function besideCaption(
  caption: Box,
  stops: Box[],
  pageWidth: number,
  pageHeight: number,
  above: boolean,
): Box {
  const sameColumn = (box: Box): boolean => box.x0 < caption.x1 && caption.x0 < box.x1;
  const inColumn = stops.filter(sameColumn);
  const y0 = above
    ? Math.max(0, ...inColumn.filter((box) => box.y0 < caption.y0).map((box) => box.y1))
    : caption.y1;
  const y1 = above
    ? caption.y0
    : Math.min(pageHeight, ...inColumn.filter((box) => box.y0 > caption.y0).map((box) => box.y0));
  const beside = stops.filter((box) => !sameColumn(box) && box.y1 > y0 && box.y0 < y1);
  return {
    x0: Math.max(0, ...beside.filter((box) => box.x1 <= caption.x0).map((box) => box.x1)),
    y0,
    x1: Math.min(pageWidth, ...beside.filter((box) => box.x0 >= caption.x1).map((box) => box.x0)),
    y1,
  };
}

/**
 * Finds the drawings announced by a caption (in points). A flow chart of
 * frames, thin arrows and small icons leaves next to nothing for the region
 * search, whose job is to tell a figure from a table with its rules, yet the
 * caption says what it is: all the ink between it and the nearest running
 * text, above it or else below it. Thin lines on their own stay out, for a
 * header's rule may be in that space too.
 */
export function captionedDrawings(
  ink: Uint8Array,
  width: number,
  height: number,
  scale: number,
  texts: TextBox[],
): Box[] {
  const pageWidth = width / scale;
  const pageHeight = height / scale;
  const lines = textLines(texts);
  const isCaption = (line: TextLine): boolean => DRAWING_CAPTION.test(line.text);
  const stops = lines.filter((line) => line.running || isCaption(line)).map((line) => line.box);

  const drawings: Box[] = [];
  for (const caption of lines.filter(isCaption)) {
    for (const above of [true, false]) {
      const others = stops.filter((box) => box !== caption.box);
      const space = besideCaption(caption.box, others, pageWidth, pageHeight, above);
      const pieces = findRegions(
        windowOf(ink, width, height, scaleBox(space, scale)),
        width,
        height,
        Math.max(1, Math.round(PIECE_CELL_PT * scale)),
        PIECE_GAP_CELLS,
        Math.max(1, Math.round(MIN_PIECE_PT * scale)),
      );
      if (pieces.length === 0) continue;
      const drawing = scaleBox(pieces.reduce(unionBox), 1 / scale);
      const big =
        drawing.x1 - drawing.x0 >= MIN_DRAWING_PT && drawing.y1 - drawing.y0 >= MIN_DRAWING_PT;
      if (big && textCoverage(drawing, texts) < TEXT_CONTAINER) drawings.push(drawing);
      break;
    }
  }
  return drawings;
}

/** A copy of the mask that keeps only what lies inside a box. */
function windowOf(ink: Uint8Array, width: number, height: number, box: Box): Uint8Array {
  const out = new Uint8Array(ink.length);
  const x0 = clamp(Math.round(box.x0), 0, width);
  const x1 = clamp(Math.round(box.x1), x0, width);
  const y1 = clamp(Math.round(box.y1), 0, height);
  for (let y = clamp(Math.round(box.y0), 0, height); y < y1; y++) {
    out.set(ink.subarray(y * width + x0, y * width + x1), y * width + x0);
  }
  return out;
}

/** Multiplies a box's coordinates: points to pixels and back. */
export function scaleBox(box: Box, scale: number): Box {
  return { x0: box.x0 * scale, y0: box.y0 * scale, x1: box.x1 * scale, y1: box.y1 * scale };
}

function boxGap(a: Box, b: Box): number {
  const dx = Math.max(a.x0 - b.x1, b.x0 - a.x1, 0);
  const dy = Math.max(a.y0 - b.y1, b.y0 - a.y1, 0);
  return Math.max(dx, dy);
}

function unionBox(a: Box, b: Box): Box {
  return {
    x0: Math.min(a.x0, b.x0),
    y0: Math.min(a.y0, b.y0),
    x1: Math.max(a.x1, b.x1),
    y1: Math.max(a.y1, b.y1),
  };
}

/**
 * Makes the figures of a Word page whole: each one takes in the labels
 * around it, and those with nothing but blank space between them become a
 * single picture. A diagram or a chart drawn with vector lines and real
 * text would otherwise fall apart into pieces and loose lines of text.
 */
export function growOverLabels(figures: Box[], texts: TextBox[]): Box[] {
  const isLabel = labelRuns(texts);
  const solid = texts.filter((_, index) => !isLabel[index]).map((text) => text.box);
  const pending = new Set(texts.filter((_, index) => isLabel[index]).map((text) => text.box));
  // Text a figure already holds is its own business: only what the union
  // would newly take in can stop it from growing.
  const blocked = (union: Box, parts: Box[], others: Iterable<Box>): boolean => {
    for (const other of others) {
      if (centerInside(other, union) && !parts.some((part) => centerInside(other, part))) {
        return true;
      }
    }
    return false;
  };

  const grown = figures.slice();
  for (let changed = true; changed;) {
    changed = false;
    for (let index = 0; index < grown.length; index++) {
      for (const label of pending) {
        if (boxGap(grown[index]!, label) > LABEL_REACH_PT) continue;
        const union = unionBox(grown[index]!, label);
        if (blocked(union, [grown[index]!], solid)) continue;
        grown[index] = union;
        pending.delete(label);
        changed = true;
      }
    }
  }
  return mergeWhile(grown, (a, b) => {
    const union = unionBox(a, b);
    return !blocked(union, [a, b], solid) && !blocked(union, [a, b], pending);
  });
}

/**
 * Decides what to do with each region (in points).
 *
 * Word needs the picture with its labels in it, or they would end up as
 * loose lines in the text; a shaded box behind a paragraph is not a
 * picture at all. In PowerPoint nothing moves, so all of them can become
 * pictures with the labels staying as editable text on top.
 */
export function classifyRegions(
  regions: Box[],
  texts: TextBox[],
  pageWidth: number,
  pageHeight: number,
  format: OfficeFormat,
): PageRegions {
  const result: PageRegions = { figures: [], absorbed: new Set() };
  const pageArea = pageWidth * pageHeight;
  const totalChars = texts.reduce((sum, text) => sum + text.text.length, 0);

  for (const region of regions) {
    if (boxArea(region) / pageArea >= BACKGROUND_COVER) {
      // A scan or a full-bleed picture: the slide background, or the text
      // of its OCR layer in Word, already stand for it.
      if (format === 'pptx' || totalChars >= MIN_PAGE_TEXT) continue;
    } else if (format === 'docx' && textCoverage(region, texts) >= TEXT_CONTAINER) {
      continue;
    }
    result.figures.push(region);
  }
  if (format === 'docx') {
    result.figures = growOverLabels(result.figures, texts);
    texts.forEach((text, index) => {
      if (result.figures.some((figure) => centerInside(text.box, figure))) {
        result.absorbed.add(index);
      }
    });
  } else if (result.figures.length > MAX_SLIDE_FIGURES) {
    result.figures = [];
  }
  return result;
}

function centerInside(box: Box, region: Box): boolean {
  const x = (box.x0 + box.x1) / 2;
  const y = (box.y0 + box.y1) / 2;
  return x >= region.x0 && x <= region.x1 && y >= region.y0 && y <= region.y1;
}

function boxArea(box: Box): number {
  return Math.max(box.x1 - box.x0, 0) * Math.max(box.y1 - box.y0, 0);
}
