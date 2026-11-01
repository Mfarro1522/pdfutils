// Choices of the OCR view that do not depend on the UI.
import type { Locale } from './i18n/messages';

/** Names of the common Tesseract packs, each in its own language. */
const LANGUAGE_NAMES: Record<string, string> = {
  spa: 'Español',
  eng: 'English',
  fra: 'Français',
  deu: 'Deutsch',
  por: 'Português',
  ita: 'Italiano',
  cat: 'Català',
};

const LOCALE_LANGUAGE: Record<Locale, string> = { es: 'spa', en: 'eng' };

export function languageLabel(code: string): string {
  return LANGUAGE_NAMES[code] ?? code;
}

/** The pack matching the UI language; it may not be installed. */
export function wantedLanguage(locale: Locale): string {
  return LOCALE_LANGUAGE[locale];
}

/** Prefers the UI language, then the rest of the installed packs. */
export function defaultLanguage(installed: string[], locale: Locale): string {
  const wanted = wantedLanguage(locale);
  if (installed.includes(wanted)) return wanted;
  for (const known of Object.keys(LANGUAGE_NAMES)) {
    if (installed.includes(known)) return known;
  }
  return installed[0] ?? '';
}

function isPdf(name: string): boolean {
  return name.toLowerCase().endsWith('.pdf');
}

/**
 * Images can be combined into one PDF, while a scanned PDF is processed
 * alone: a new PDF replaces the selection, and new images replace a PDF.
 */
export function mergeOcrSelection<T extends { name: string }>(current: T[], incoming: T[]): T[] {
  const pdf = incoming.find((file) => isPdf(file.name));
  if (pdf) return [pdf];
  return [...current.filter((file) => !isPdf(file.name)), ...incoming];
}

export function isPdfSelection(files: { name: string }[]): boolean {
  return files.length === 1 && isPdf(files[0]!.name);
}
