import { describe, expect, it } from 'vitest';
import {
  classifyRegions,
  edgeColor,
  findRegions,
  captionedDrawings,
  growOverLabels,
  growToInk,
  hasInkOutside,
  inkMask,
  joinConnected,
  sampleRunPaint,
  textCoverage,
  toHex,
  withoutRules,
  type Box,
  type PixelBuffer,
  type TextBox,
} from './pageanalysis';

const WHITE = [255, 255, 255, 255];

function canvas(width: number, height: number, color = WHITE): PixelBuffer {
  const data = new Uint8ClampedArray(width * height * 4);
  for (let i = 0; i < data.length; i += 4) data.set(color, i);
  return { data, width, height };
}

function paint(buf: PixelBuffer, box: Box, color: number[]): void {
  for (let y = box.y0; y < box.y1; y++) {
    for (let x = box.x0; x < box.x1; x++) {
      buf.data.set(color, (y * buf.width + x) * 4);
    }
  }
}

function mask(width: number, height: number, boxes: Box[]): Uint8Array {
  const out = new Uint8Array(width * height);
  for (const box of boxes) {
    for (let y = box.y0; y < box.y1; y++) {
      out.fill(1, y * width + box.x0, y * width + box.x1);
    }
  }
  return out;
}

describe('edgeColor', () => {
  it('finds a white page despite a picture touching one edge', () => {
    const page = canvas(100, 100);
    paint(page, { x0: 0, y0: 40, x1: 30, y1: 60 }, [10, 20, 30, 255]);
    expect(edgeColor(page)).toEqual([255, 255, 255]);
  });

  it('finds a colored page', () => {
    expect(edgeColor(canvas(50, 50, [20, 40, 200, 255]))).toEqual([20, 40, 200]);
  });
});

describe('inkMask', () => {
  it('marks what differs from the page color, ignoring slight noise', () => {
    const page = canvas(4, 1);
    paint(page, { x0: 1, y0: 0, x1: 2, y1: 1 }, [250, 250, 250, 255]);
    paint(page, { x0: 3, y0: 0, x1: 4, y1: 1 }, [100, 100, 100, 255]);
    expect(Array.from(inkMask(page, [255, 255, 255]))).toEqual([0, 0, 0, 1]);
  });
});

describe('withoutRules', () => {
  it('removes the lines of a table grid', () => {
    const w = 200;
    const h = 100;
    const grid = mask(w, h, [
      { x0: 10, y0: 10, x1: 190, y1: 12 },
      { x0: 10, y0: 50, x1: 190, y1: 52 },
      { x0: 10, y0: 88, x1: 190, y1: 90 },
      { x0: 10, y0: 10, x1: 12, y1: 90 },
      { x0: 188, y0: 10, x1: 190, y1: 90 },
    ]);
    const out = withoutRules(grid, w, h, 40, 4);
    expect(findRegions(out, w, h, 8, 1, 8)).toEqual([]);
  });

  it('keeps filled shapes', () => {
    const w = 200;
    const h = 100;
    const shape = mask(w, h, [{ x0: 20, y0: 20, x1: 180, y1: 80 }]);
    const out = withoutRules(shape, w, h, 40, 4);
    expect(out.reduce((a, b) => a + b, 0)).toBe(160 * 60);
  });

  it('keeps short strokes', () => {
    const w = 100;
    const h = 20;
    const stroke = mask(w, h, [{ x0: 10, y0: 10, x1: 30, y1: 12 }]);
    expect(withoutRules(stroke, w, h, 40, 4)).toEqual(stroke);
  });
});

describe('findRegions', () => {
  it('joins nearby parts and separates distant ones', () => {
    const w = 400;
    const h = 200;
    const ink = mask(w, h, [
      // Two bars of a chart, close together.
      { x0: 20, y0: 40, x1: 50, y1: 120 },
      { x0: 58, y0: 60, x1: 88, y1: 120 },
      // A distant picture.
      { x0: 300, y0: 40, x1: 380, y1: 120 },
    ]);
    const regions = findRegions(ink, w, h, 8, 2, 16);
    expect(regions).toHaveLength(2);
    expect(regions).toContainEqual({ x0: 20, y0: 40, x1: 88, y1: 120 });
    expect(regions).toContainEqual({ x0: 300, y0: 40, x1: 380, y1: 120 });
  });

  it('drops regions below the minimum size', () => {
    const w = 100;
    const h = 100;
    const ink = mask(w, h, [{ x0: 10, y0: 10, x1: 15, y1: 15 }]);
    expect(findRegions(ink, w, h, 8, 1, 16)).toEqual([]);
  });

  it('merges regions whose boxes overlap', () => {
    const w = 300;
    const h = 300;
    // A piece inside the corner of an L: too far to join by distance,
    // but a separate picture would overlap the L's picture.
    const ink = mask(w, h, [
      { x0: 10, y0: 10, x1: 280, y1: 30 },
      { x0: 10, y0: 10, x1: 30, y1: 280 },
      { x0: 120, y0: 120, x1: 200, y1: 200 },
    ]);
    expect(findRegions(ink, w, h, 8, 1, 8)).toEqual([{ x0: 10, y0: 10, x1: 280, y1: 280 }]);
  });
});

describe('growToInk', () => {
  it('extends a region over the axes that touch it', () => {
    const w = 100;
    const h = 100;
    const ink = mask(w, h, [
      { x0: 30, y0: 30, x1: 60, y1: 60 },
      // The chart's X axis, right below the bars.
      { x0: 20, y0: 60, x1: 80, y1: 62 },
    ]);
    const grown = growToInk({ x0: 30, y0: 30, x1: 60, y1: 60 }, ink, w, h);
    expect(grown).toEqual({ x0: 20, y0: 30, x1: 80, y1: 62 });
  });

  it('stops at white space', () => {
    const w = 100;
    const h = 100;
    const ink = mask(w, h, [
      { x0: 30, y0: 30, x1: 60, y1: 60 },
      { x0: 30, y0: 70, x1: 60, y1: 80 },
    ]);
    const box = { x0: 30, y0: 30, x1: 60, y1: 60 };
    expect(growToInk(box, ink, w, h)).toEqual(box);
  });
});

describe('joinConnected', () => {
  it('joins the two ends of a shape linked by a long side', () => {
    const w = 200;
    const h = 60;
    const left = { x0: 10, y0: 10, x1: 30, y1: 50 };
    const right = { x0: 170, y0: 10, x1: 190, y1: 50 };
    const ink = mask(w, h, [left, right, { x0: 30, y0: 10, x1: 170, y1: 11 }]);
    expect(joinConnected([left, right], ink, w)).toEqual([{ x0: 10, y0: 10, x1: 190, y1: 50 }]);
  });

  it('joins boxes linked vertically and boxes that overlap', () => {
    const w = 60;
    const h = 200;
    const top = { x0: 10, y0: 10, x1: 50, y1: 30 };
    const bottom = { x0: 10, y0: 170, x1: 50, y1: 190 };
    const ink = mask(w, h, [top, bottom, { x0: 20, y0: 30, x1: 21, y1: 170 }]);
    expect(joinConnected([top, bottom], ink, w)).toEqual([{ x0: 10, y0: 10, x1: 50, y1: 190 }]);

    const a = { x0: 0, y0: 0, x1: 20, y1: 20 };
    const b = { x0: 10, y0: 10, x1: 30, y1: 30 };
    expect(joinConnected([a, b], new Uint8Array(w * h), w)).toEqual([
      { x0: 0, y0: 0, x1: 30, y1: 30 },
    ]);
  });

  it('keeps apart what only blank space separates', () => {
    const w = 200;
    const h = 60;
    const left = { x0: 10, y0: 10, x1: 30, y1: 50 };
    const right = { x0: 170, y0: 10, x1: 190, y1: 50 };
    // A stroke that stops halfway links nothing.
    const ink = mask(w, h, [left, right, { x0: 30, y0: 10, x1: 100, y1: 11 }]);
    expect(joinConnected([left, right], ink, w)).toEqual([left, right]);
  });
});

describe('hasInkOutside', () => {
  const w = 50;
  const h = 50;
  const ink = mask(w, h, [{ x0: 10, y0: 10, x1: 20, y1: 20 }]);

  it('is false when the boxes cover all the ink', () => {
    expect(hasInkOutside(ink, w, h, [{ x0: 5, y0: 5, x1: 25, y1: 25 }])).toBe(false);
  });

  it('is true when some ink is left', () => {
    expect(hasInkOutside(ink, w, h, [{ x0: 10, y0: 10, x1: 15, y1: 15 }])).toBe(true);
    expect(hasInkOutside(ink, w, h, [])).toBe(true);
  });
});

describe('sampleRunPaint', () => {
  const box = { x0: 10, y0: 10, x1: 40, y1: 20 };

  it('reports text with no pixels as hidden', () => {
    const bare = canvas(50, 30);
    expect(sampleRunPaint(bare, bare, box)).toEqual({ color: '', hidden: true });
  });

  it('finds the color of the glyph core, not the antialiased edge', () => {
    const bare = canvas(50, 30);
    const full = canvas(50, 30);
    paint(full, { x0: 12, y0: 12, x1: 14, y1: 14 }, [240, 180, 180, 255]);
    paint(full, { x0: 14, y0: 12, x1: 16, y1: 14 }, [200, 30, 30, 255]);
    expect(sampleRunPaint(full, bare, box)).toEqual({ color: 'C81E1E', hidden: false });
  });

  it('treats near-black as the default color', () => {
    const bare = canvas(50, 30);
    const full = canvas(50, 30);
    paint(full, { x0: 12, y0: 12, x1: 14, y1: 14 }, [20, 20, 20, 255]);
    expect(sampleRunPaint(full, bare, box)).toEqual({ color: '', hidden: false });
  });

  it('finds white text over a dark shape', () => {
    const bare = canvas(50, 30, [0, 0, 80, 255]);
    const full = canvas(50, 30, [0, 0, 80, 255]);
    paint(full, { x0: 12, y0: 12, x1: 14, y1: 14 }, [255, 255, 255, 255]);
    expect(sampleRunPaint(full, bare, box).color).toBe('FFFFFF');
  });

  it('survives a box outside the page', () => {
    const bare = canvas(50, 30);
    const away = { x0: 200, y0: 200, x1: 240, y1: 220 };
    expect(sampleRunPaint(bare, bare, away).hidden).toBe(true);
  });
});

describe('toHex', () => {
  it('pads each channel', () => {
    expect(toHex([0, 10, 255])).toBe('000AFF');
  });
});

describe('classifyRegions', () => {
  const PAGE_W = 600;
  const PAGE_H = 800;
  const page = { x0: 0, y0: 0, x1: PAGE_W, y1: PAGE_H };
  const figure = { x0: 100, y0: 100, x1: 400, y1: 300 };
  const label = { box: { x0: 120, y0: 120, x1: 160, y1: 130 }, text: 'Ventas', size: 9 };
  const longText = {
    box: { x0: 50, y0: 500, x1: 550, y1: 520 },
    text: 'Un párrafo normal de la página, con muchas más letras de las que caben en una etiqueta.',
    size: 11,
  };

  it('turns a chart into a picture that absorbs its labels in Word', () => {
    const result = classifyRegions([figure], [label, longText], PAGE_W, PAGE_H, 'docx');
    expect(result.figures).toEqual([figure]);
    expect([...result.absorbed]).toEqual([0]);
  });

  it('leaves the labels as editable text in PowerPoint', () => {
    const result = classifyRegions([figure], [label, longText], PAGE_W, PAGE_H, 'pptx');
    expect(result.figures).toEqual([figure]);
    expect(result.absorbed.size).toBe(0);
  });

  it('treats a shaded box full of text as text, not as a picture, in Word', () => {
    const shaded = { x0: 50, y0: 490, x1: 550, y1: 530 };
    const result = classifyRegions([shaded], [longText], PAGE_W, PAGE_H, 'docx');
    expect(result.figures).toEqual([]);
    expect(result.absorbed.size).toBe(0);
  });

  it('keeps a scan with no text as a picture in Word', () => {
    const result = classifyRegions([page], [], PAGE_W, PAGE_H, 'docx');
    expect(result.figures).toEqual([page]);
  });

  it('drops the picture of a scan with an OCR layer in Word: the text is the point', () => {
    const result = classifyRegions([page], [longText], PAGE_W, PAGE_H, 'docx');
    expect(result.figures).toEqual([]);
    expect(result.absorbed.size).toBe(0);
  });

  it('leaves a full-page raster in the slide background in PowerPoint', () => {
    const result = classifyRegions([page], [], PAGE_W, PAGE_H, 'pptx');
    expect(result.figures).toEqual([]);
  });

  it('leaves too many small shapes in the slide background', () => {
    const dots = Array.from({ length: 30 }, (_, i) => ({
      x0: i * 15,
      y0: 10,
      x1: i * 15 + 10,
      y1: 20,
    }));
    expect(classifyRegions(dots, [], PAGE_W, PAGE_H, 'pptx').figures).toEqual([]);
  });
});

describe('growOverLabels', () => {
  const chart = { x0: 100, y0: 100, x1: 300, y1: 250 };
  const text = (x0: number, y0: number, x1: number, y1: number, value: string, size = 9) => ({
    box: { x0, y0, x1, y1 },
    text: value,
    size,
  });
  const paragraphLine = (y: number) =>
    text(
      50,
      y,
      550,
      y + 12,
      'Una línea larga de párrafo con mucho más texto que cualquier etiqueta.',
    );

  it('takes in the axis labels around a chart, step by step', () => {
    const labels = [
      text(90, 255, 120, 265, '0'),
      text(120, 268, 200, 278, 'Meses del año'),
      text(310, 120, 360, 130, 'Leyenda'),
    ];
    expect(growOverLabels([chart], labels)).toEqual([{ x0: 90, y0: 100, x1: 360, y1: 278 }]);
  });

  it('leaves out labels that are too far', () => {
    expect(growOverLabels([chart], [text(500, 120, 540, 130, 'Lejos')])).toEqual([chart]);
  });

  it('leaves the sentence that introduces a figure as text', () => {
    const intro = text(100, 85, 280, 95, 'La figura muestra lo siguiente:');
    expect(growOverLabels([chart], [intro])).toEqual([chart]);
  });

  it('leaves a bold subheading as text', () => {
    const heading = { ...text(100, 85, 200, 95, 'Resultados'), bold: true };
    expect(growOverLabels([chart], [heading])).toEqual([chart]);
  });

  it('leaves the caption as text', () => {
    const caption = text(150, 255, 300, 265, 'Figura 3: ventas');
    expect(growOverLabels([chart], [caption])).toEqual([chart]);
  });

  it('leaves the tail of a paragraph as text', () => {
    const tail = text(50, 262, 120, 274, 'fin de frase.');
    const figure = { x0: 50, y0: 278, x1: 300, y1: 400 };
    expect(growOverLabels([figure], [paragraphLine(248), tail])).toEqual([figure]);
  });

  it('leaves a heading as text: it is larger than the rest of the page', () => {
    const heading = text(100, 80, 300, 96, '2. Resultados', 16);
    const body = paragraphLine(400);
    expect(growOverLabels([chart], [heading, body])).toEqual([chart]);
  });

  it('leaves the items of a list as text', () => {
    const item = text(310, 120, 400, 130, '• Primer punto');
    expect(growOverLabels([chart], [item])).toEqual([chart]);
  });

  it('never grows across running text', () => {
    // The line in between would be swallowed by taking the label below it.
    const far = text(100, 268, 140, 278, 'Eje');
    expect(growOverLabels([chart], [paragraphLine(251), far])).toEqual([chart]);
  });

  it('joins figures with nothing but blank space between them', () => {
    const other = { x0: 350, y0: 100, x1: 500, y1: 250 };
    expect(growOverLabels([chart, other], [])).toEqual([{ x0: 100, y0: 100, x1: 500, y1: 250 }]);
  });

  it('keeps apart figures with text between them', () => {
    const other = { x0: 100, y0: 400, x1: 300, y1: 500 };
    const between = paragraphLine(320);
    expect(growOverLabels([chart, other], [between])).toEqual([chart, other]);
    const caption = text(150, 320, 250, 330, 'Figura 3');
    expect(growOverLabels([chart, other], [caption])).toEqual([chart, other]);
  });

  it('keeps apart logos around a short title out of reach', () => {
    const top = { x0: 100, y0: 50, x1: 200, y1: 100 };
    const bottom = { x0: 100, y0: 500, x1: 200, y1: 550 };
    const title = text(120, 300, 180, 310, 'Portada');
    expect(growOverLabels([top, bottom], [title])).toEqual([top, bottom]);
  });
});

describe('textCoverage', () => {
  const region = { x0: 0, y0: 0, x1: 100, y1: 100 };

  it('adds up the text centered inside', () => {
    const inside = { box: { x0: 0, y0: 0, x1: 50, y1: 50 }, text: 'a', size: 9 };
    const outside = { box: { x0: 200, y0: 0, x1: 250, y1: 50 }, text: 'b', size: 9 };
    expect(textCoverage(region, [inside, outside])).toBe(0.25);
  });

  it('is zero for an empty box', () => {
    expect(textCoverage({ x0: 5, y0: 5, x1: 5, y1: 5 }, [])).toBe(0);
  });
});

describe('captionedDrawings', () => {
  const W = 612;
  const H = 792;
  const inkWith = (boxes: Box[]): Uint8Array => {
    const ink = new Uint8Array(W * H);
    for (const b of boxes) {
      for (let y = b.y0; y < b.y1; y++) ink.fill(1, y * W + b.x0, y * W + b.x1);
    }
    return ink;
  };
  const line = (text: string, x0: number, y0: number, size = 12): TextBox => ({
    text,
    size,
    box: { x0, y0, x1: x0 + text.length * size * 0.5, y1: y0 + size },
  });
  const LONG = 'una linea de texto corrido, mucho mas larga que cualquier etiqueta de un dibujo';

  it('gathers small pieces and frames up to the running text', () => {
    // A frame with just its four sides, an arrow and an icon: nothing the
    // region search would call a figure.
    const frame = [
      { x0: 300, y0: 200, x1: 500, y1: 201 },
      { x0: 300, y0: 300, x1: 500, y1: 301 },
      { x0: 300, y0: 200, x1: 301, y1: 301 },
      { x0: 499, y0: 200, x1: 500, y1: 301 },
    ];
    const ink = inkWith([
      ...frame,
      { x0: 200, y0: 240, x1: 250, y1: 248 },
      { x0: 100, y0: 230, x1: 118, y1: 250 },
    ]);
    const texts = [line(LONG, 72, 150), line('Figure 7: flujo del proceso', 72, 340)];
    const [drawing, ...rest] = captionedDrawings(ink, W, H, 1, texts);
    expect(rest).toEqual([]);
    expect(drawing).toEqual({ x0: 100, y0: 200, x1: 500, y1: 301 });
  });

  it('leaves out a thin rule far from the drawing, like a header one', () => {
    const ink = inkWith([
      { x0: 72, y0: 60, x1: 540, y1: 61 },
      { x0: 100, y0: 200, x1: 300, y1: 300 },
    ]);
    const [drawing] = captionedDrawings(ink, W, H, 1, [line('Figura 1. Mapa', 72, 340)]);
    expect(drawing!.y0).toBe(200);
  });

  it('looks below when the caption goes first', () => {
    const ink = inkWith([{ x0: 100, y0: 300, x1: 300, y1: 400 }]);
    const [drawing] = captionedDrawings(ink, W, H, 1, [
      line(LONG, 72, 150),
      line('Figura 1', 72, 200),
    ]);
    expect(drawing).toEqual({ x0: 100, y0: 300, x1: 300, y1: 400 });
  });

  it('ignores sentences, table captions and framed text', () => {
    const ink = inkWith([{ x0: 100, y0: 200, x1: 300, y1: 300 }]);
    expect(captionedDrawings(ink, W, H, 1, [line('Figure 3 shows the flow', 72, 340)])).toEqual([]);
    expect(captionedDrawings(ink, W, H, 1, [line('Tabla 2: datos', 72, 340)])).toEqual([]);
    const filled = [210, 225, 240, 255, 270].map((y) => line('palabras dentro del marco', 100, y));
    expect(captionedDrawings(ink, W, H, 1, [...filled, line('Figure 3: lista', 72, 340)])).toEqual(
      [],
    );
  });

  it('stays inside its column', () => {
    const ink = inkWith([
      { x0: 72, y0: 200, x1: 250, y1: 300 },
      { x0: 340, y0: 200, x1: 500, y1: 300 },
    ]);
    const neighbor = [100, 200, 300].map((y) => line(LONG.slice(0, 50), 320, y, 8));
    const [drawing] = captionedDrawings(ink, W, H, 1, [
      ...neighbor,
      line('Figure 1: izquierda', 72, 340),
    ]);
    expect(drawing!.x1).toBe(250);
  });
});

describe('growOverLabels regressions', () => {
  const label = (text: string, x0: number, y0: number, size: number, bold = false): TextBox => ({
    text,
    size,
    bold,
    box: { x0, y0, x1: x0 + 10, y1: y0 + size },
  });

  it('takes in labels larger than the tiny ones that dominate a drawing', () => {
    const inside = Array.from({ length: 20 }, (_, i) =>
      label('nodo pequeño', 200, 100 + i * 10, 4),
    );
    const [figure] = growOverLabels(
      [{ x0: 150, y0: 100, x1: 400, y1: 320 }],
      [...inside, label('1983', 130, 150, 5)],
    );
    expect(figure!.x0).toBe(130);
  });

  it('is not blocked by solid text the figure already holds', () => {
    const texts = [label('Título en negrita', 200, 150, 10, true), label('leyenda', 410, 150, 10)];
    const [figure] = growOverLabels([{ x0: 150, y0: 100, x1: 400, y1: 320 }], texts);
    expect(figure!.x1).toBe(420);
  });
});
