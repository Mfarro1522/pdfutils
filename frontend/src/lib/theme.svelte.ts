export type Theme = 'light' | 'dark' | 'auto';

const STORAGE_KEY = 'pdfutils.theme';

function initialTheme(): Theme {
  try {
    const stored = localStorage.getItem(STORAGE_KEY);
    if (stored === 'light' || stored === 'dark' || stored === 'auto') return stored;
  } catch {
    // Storage unavailable: follow the system preference.
  }
  return 'auto';
}

export const theme = $state({ value: initialTheme() });

function apply(): void {
  document.documentElement.dataset.theme = theme.value === 'auto' ? '' : theme.value;
}

export function setTheme(value: Theme): void {
  theme.value = value;
  try {
    localStorage.setItem(STORAGE_KEY, value);
  } catch {
    // Storage unavailable: keep the change in memory only.
  }
  apply();
}

export function cycleTheme(): void {
  const order: Theme[] = ['auto', 'light', 'dark'];
  setTheme(order[(order.indexOf(theme.value) + 1) % order.length]);
}

apply();
