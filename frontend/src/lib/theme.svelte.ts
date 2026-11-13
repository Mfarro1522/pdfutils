import { tick } from 'svelte';

export type Theme = 'auto' | 'light' | 'dark' | 'terminal' | 'arcade' | 'glass' | 'paper';

const STORAGE_KEY = 'pdfutils.theme';
const THEMES: readonly Theme[] = ['auto', 'light', 'dark', 'terminal', 'arcade', 'glass', 'paper'];

function isTheme(value: string | null): value is Theme {
  return THEMES.includes(value as Theme);
}

function initialTheme(): Theme {
  try {
    const stored = localStorage.getItem(STORAGE_KEY);
    if (isTheme(stored)) return stored;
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

/**
 * The theme after `current`. The plain theme that matches the system is
 * left out of the cycle: it looks exactly like `auto`, so landing on it
 * would make a click appear to do nothing.
 */
export function nextTheme(current: Theme, systemIsDark: boolean): Theme {
  const order: Theme[] = [
    'auto',
    systemIsDark ? 'light' : 'dark',
    'terminal',
    'arcade',
    'glass',
    'paper',
  ];
  // A stored plain theme matching the system sits where `auto` does.
  const index = Math.max(order.indexOf(current), 0);
  return order[(index + 1) % order.length];
}

function mediaMatches(query: string): boolean {
  return typeof window.matchMedia === 'function' && window.matchMedia(query).matches;
}

export function cycleTheme(): void {
  const next = nextTheme(theme.value, mediaMatches('(prefers-color-scheme: dark)'));
  // A cross-fade avoids an abrupt brightness jump between themes.
  if (
    typeof document.startViewTransition === 'function' &&
    !mediaMatches('(prefers-reduced-motion: reduce)')
  ) {
    document.startViewTransition(async () => {
      setTheme(next);
      await tick();
    });
    return;
  }
  setTheme(next);
}

apply();
