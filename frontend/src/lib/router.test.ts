import { describe, expect, it } from 'vitest';
import { parseHash, type Route } from './router.svelte';

describe('parseHash', () => {
  it('parses the home route', () => {
    expect(parseHash('')).toEqual({ name: 'home' });
    expect(parseHash('#/')).toEqual({ name: 'home' });
    expect(parseHash('#/whatever/else')).toEqual({ name: 'home' });
  });

  it('parses tool routes', () => {
    const want: Route = { name: 'tool', id: 'merge' };
    expect(parseHash('#/tool/merge')).toEqual(want);
    expect(parseHash('#/tool/pdf-to-images')).toEqual({ name: 'tool', id: 'pdf-to-images' });
  });

  it('rejects malformed tool ids', () => {
    expect(parseHash('#/tool/NotACase')).toEqual({ name: 'home' });
    expect(parseHash('#/tool/merge/extra')).toEqual({ name: 'home' });
  });
});
