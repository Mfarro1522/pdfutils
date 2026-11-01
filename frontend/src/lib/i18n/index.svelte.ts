import { messages, type Locale, type MessageKey } from './messages';

type CountKey =
  'common.selectedFiles' | 'common.rejectedFiles' | 'tools.pdfoffice.pagesWithoutText';

const STORAGE_KEY = 'pdfutils.locale';

function initialLocale(): Locale {
  try {
    const stored = localStorage.getItem(STORAGE_KEY);
    if (stored === 'es' || stored === 'en') return stored;
  } catch {
    // Storage unavailable: fall through to the system language.
  }
  return navigator.language?.toLowerCase().startsWith('es') ? 'es' : 'en';
}

export const i18n = $state({ locale: initialLocale() });

export function setLocale(locale: Locale): void {
  i18n.locale = locale;
  try {
    localStorage.setItem(STORAGE_KEY, locale);
  } catch {
    // Storage unavailable: keep the change in memory only.
  }
  document.documentElement.lang = locale;
}

function lookup(locale: Locale, key: MessageKey | CountKey): unknown {
  return key
    .split('.')
    .reduce<unknown>((node, part) => (node as Record<string, unknown>)?.[part], messages[locale]);
}

export function t(key: MessageKey): string {
  const value = lookup(i18n.locale, key);
  return typeof value === 'string' ? value : key;
}

/** Translates a message that takes a count (pluralization). */
export function tn(key: CountKey, count: number): string {
  const value = lookup(i18n.locale, key);
  return typeof value === 'function' ? value(count) : String(count);
}
