import { describe, expect, it } from 'vitest';
import { nextTheme, type Theme } from './theme.svelte';

function cycle(start: Theme, systemIsDark: boolean, clicks: number): Theme[] {
  const seen: Theme[] = [];
  let current = start;
  for (let i = 0; i < clicks; i += 1) {
    current = nextTheme(current, systemIsDark);
    seen.push(current);
  }
  return seen;
}

describe('nextTheme', () => {
  it('visits every look and returns to the start', () => {
    expect(cycle('auto', false, 6)).toEqual([
      'dark',
      'terminal',
      'arcade',
      'glass',
      'paper',
      'auto',
    ]);
    expect(cycle('auto', true, 6)).toEqual([
      'light',
      'terminal',
      'arcade',
      'glass',
      'paper',
      'auto',
    ]);
  });

  it('never lands on the plain theme that looks like auto', () => {
    expect(cycle('auto', false, 10)).not.toContain('light');
    expect(cycle('auto', true, 10)).not.toContain('dark');
  });

  it('moves on from a stored plain theme that matches the system', () => {
    expect(nextTheme('light', false)).toBe('dark');
    expect(nextTheme('dark', true)).toBe('light');
  });

  it('papel: cycle reaches paper after glass', () => {
    expect(nextTheme('glass', false)).toBe('paper');
    expect(nextTheme('glass', true)).toBe('paper');
  });

  it('papel: paper wraps back to auto', () => {
    expect(nextTheme('paper', false)).toBe('auto');
    expect(nextTheme('paper', true)).toBe('auto');
  });
});
