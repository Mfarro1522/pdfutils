import * as pdfjs from 'pdfjs-dist';
import { describe, expect, it } from 'vitest';
import { placeRun, renderScale, runBox, withoutTextFilter } from './pdfextract';
import { ocrDpi } from './pdfconvert';

describe('placeRun', () => {
  it('turns the PDF transform into top-left page points', () => {
    const item = { str: 'hola', width: 20, transform: [12, 0, 0, 12, 72, 700] };
    const run = placeRun(item, [1, 0, 0, -1, 0, 792]);
    expect(run).toEqual({ text: 'hola', x: 72, y: 92, width: 20, size: 12 });
  });

  it('reports the angle of rotated text', () => {
    const item = { str: 'v', width: 5, transform: [0, 12, -12, 0, 30, 400] };
    const run = placeRun(item, [1, 0, 0, -1, 0, 792]);
    expect(run.angle).toBeCloseTo(-90);
    expect(run.size).toBeCloseTo(12);
  });
});

describe('runBox', () => {
  it('extends around the baseline', () => {
    const box = runBox({ x: 10, y: 100, width: 50, size: 10 });
    expect(box).toEqual({ x0: 10, y0: 91.5, x1: 60, y1: 102.5 });
  });

  it('follows the rotation', () => {
    const box = runBox({ x: 10, y: 100, width: 50, size: 10, angle: 90 });
    expect(box.y1 - box.y0).toBeCloseTo(50);
    expect(box.x1 - box.x0).toBeCloseTo(11);
  });
});

describe('renderScale', () => {
  it('uses the normal scale on normal pages', () => {
    expect(renderScale(612, 792)).toBe(2);
  });

  it('caps huge pages', () => {
    const scale = renderScale(10000, 10000);
    expect(scale * 10000 * scale * 10000).toBeLessThanOrEqual(16_000_001);
  });
});

describe('withoutTextFilter', () => {
  it('drops text operators', () => {
    const filter = withoutTextFilter();
    const list = { fnArray: [pdfjs.OPS.showText, pdfjs.OPS.fill] };
    expect(filter(0, list)).toBe(false);
    expect(filter(1, list)).toBe(true);
  });

  it('spares the text of form fields, across chunks', () => {
    const filter = withoutTextFilter();
    expect(filter(0, { fnArray: [pdfjs.OPS.beginAnnotation] })).toBe(true);
    expect(filter(0, { fnArray: [pdfjs.OPS.showText] })).toBe(true);
    expect(filter(0, { fnArray: [pdfjs.OPS.endAnnotation] })).toBe(true);
    expect(filter(0, { fnArray: [pdfjs.OPS.showText] })).toBe(false);
  });
});

describe('ocrDpi', () => {
  it('gives a normal page a readable resolution, and huge ones less', () => {
    const normal = ocrDpi(612, 792);
    expect(normal).toBeGreaterThanOrEqual(200);
    expect(ocrDpi(5000, 5000)).toBeLessThan(normal);
  });
});
