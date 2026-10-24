import { beforeEach, describe, expect, it } from 'vitest';
import { messages, type Locale } from './messages';
import { i18n, setLocale, t, tn } from './index.svelte';

function keyPaths(obj: unknown, prefix = ''): string[] {
  return Object.entries(obj as Record<string, unknown>).flatMap(([key, value]) => {
    const path = prefix ? `${prefix}.${key}` : key;
    return typeof value === 'object' && value !== null ? keyPaths(value, path) : [path];
  });
}

function valueAt(obj: unknown, path: string): unknown {
  return path
    .split('.')
    .reduce<unknown>((node, part) => (node as Record<string, unknown>)?.[part], obj);
}

describe('messages', () => {
  it('keeps the es and en key sets in sync', () => {
    expect(keyPaths(messages.en)).toEqual(keyPaths(messages.es));
  });

  it('has no empty strings', () => {
    for (const locale of ['es', 'en'] as Locale[]) {
      for (const path of keyPaths(messages[locale])) {
        const value = valueAt(messages[locale], path);
        if (typeof value === 'string') {
          expect(value.trim(), `${locale}:${path}`).not.toBe('');
        }
      }
    }
  });
});

describe('i18n', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('translates for the current locale', () => {
    setLocale('es');
    expect(t('categories.organize')).toBe('Organizar');
    setLocale('en');
    expect(t('categories.organize')).toBe('Organize');
  });

  it('pluralizes counts', () => {
    setLocale('es');
    expect(tn('common.selectedFiles', 1)).toBe('1 archivo seleccionado');
    expect(tn('common.selectedFiles', 3)).toBe('3 archivos seleccionados');
  });

  it('falls back to the key for unknown messages', () => {
    setLocale('es');
    expect(t('nope.does.not.exist' as never)).toBe('nope.does.not.exist');
  });

  it('persists the locale choice', () => {
    setLocale('en');
    expect(localStorage.getItem('pdfutils.locale')).toBe('en');
    expect(document.documentElement.lang).toBe('en');
  });

  it('picks the system language by default', () => {
    expect(i18n.locale).toBe(navigator.language.toLowerCase().startsWith('es') ? 'es' : 'en');
  });
});
