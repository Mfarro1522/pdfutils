import { describe, expect, it } from 'vitest';
import {
  defaultLanguage,
  isPdfSelection,
  languageLabel,
  mergeOcrSelection,
  wantedLanguage,
} from './ocrinput';

const file = (name: string) => ({ name });

describe('defaultLanguage', () => {
  it('prefers the language of the UI', () => {
    expect(defaultLanguage(['eng', 'spa'], 'es')).toBe('spa');
    expect(defaultLanguage(['eng', 'spa'], 'en')).toBe('eng');
  });

  it('falls back to a known pack, then to whatever is installed', () => {
    expect(defaultLanguage(['afr', 'eng'], 'es')).toBe('eng');
    expect(defaultLanguage(['afr'], 'es')).toBe('afr');
  });

  it('is empty when nothing is installed', () => {
    expect(defaultLanguage([], 'es')).toBe('');
  });
});

describe('language names', () => {
  it('shows known packs by name and the rest by code', () => {
    expect(languageLabel('spa')).toBe('Español');
    expect(languageLabel('afr')).toBe('afr');
  });

  it('maps each UI language to its pack', () => {
    expect(wantedLanguage('es')).toBe('spa');
    expect(wantedLanguage('en')).toBe('eng');
  });
});

describe('mergeOcrSelection', () => {
  it('adds images to images', () => {
    const merged = mergeOcrSelection([file('a.png')], [file('b.jpg')]);
    expect(merged.map((f) => f.name)).toEqual(['a.png', 'b.jpg']);
  });

  it('lets a PDF replace the selection, alone', () => {
    const merged = mergeOcrSelection([file('a.png')], [file('c.png'), file('scan.PDF')]);
    expect(merged.map((f) => f.name)).toEqual(['scan.PDF']);
  });

  it('lets images replace a PDF', () => {
    const merged = mergeOcrSelection([file('scan.pdf')], [file('a.png')]);
    expect(merged.map((f) => f.name)).toEqual(['a.png']);
  });
});

describe('isPdfSelection', () => {
  it('tells a PDF from images', () => {
    expect(isPdfSelection([file('scan.pdf')])).toBe(true);
    expect(isPdfSelection([file('a.png')])).toBe(false);
    expect(isPdfSelection([])).toBe(false);
  });
});
