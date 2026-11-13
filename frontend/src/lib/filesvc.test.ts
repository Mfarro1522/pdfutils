import { afterEach, describe, expect, it, vi } from 'vitest';
import { pickFiles } from './filesvc.svelte';

const pickFilesMock = vi.hoisted(() => vi.fn());
vi.mock('../../wailsjs/go/app/App', () => ({
  PickFiles: pickFilesMock,
}));
vi.mock('../../wailsjs/runtime/runtime', () => ({
  OnFileDrop: vi.fn(),
  OnFileDropOff: vi.fn(),
}));

describe('filesvc', () => {
  const originalGo = (window as { go?: unknown }).go;

  afterEach(() => {
    (window as { go?: unknown }).go = originalGo;
    vi.unstubAllGlobals();
    pickFilesMock.mockReset();
  });

  it('review: filesvc reads through the local file url', async () => {
    (window as { go?: unknown }).go = {};
    const targetPath = '/home/user/100% doc.pdf';
    pickFilesMock.mockResolvedValue([targetPath]);

    const expected = new Uint8Array([10, 20, 30, 40]);
    const fetchMock = vi.fn().mockResolvedValue(new Response(expected, { status: 200 }));
    vi.stubGlobal('fetch', fetchMock);

    const picked = await pickFiles('.pdf', false);
    expect(picked).toHaveLength(1);
    const bytes = await picked[0]!.read();

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock).toHaveBeenCalledWith(`/localfile?path=${encodeURIComponent(targetPath)}`);
    expect(bytes).toEqual(expected);
  });
});
