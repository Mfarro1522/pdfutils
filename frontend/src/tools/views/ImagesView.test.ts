import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { setLocale } from '../../lib/i18n/index.svelte';
import ImagesView from './ImagesView.svelte';

vi.mock('../../../wailsjs/go/app/App', () => ({
  AbortJob: vi.fn(),
  BeginJob: vi.fn(),
  Cancel: vi.fn(),
  ConvertPage: vi.fn(),
  Externals: vi.fn(),
  OCRLanguages: vi.fn(),
  OCRPage: vi.fn(),
  OpenFile: vi.fn(),
  OpenFolder: vi.fn(),
  PickFiles: vi.fn(),
  Run: vi.fn(),
  SaveImage: vi.fn(),
  Tools: vi.fn(),
}));
vi.mock('../../../wailsjs/runtime/runtime', () => ({
  OnFileDrop: vi.fn(),
  OnFileDropOff: vi.fn(),
}));

describe('ImagesView', () => {
  afterEach(() => {
    cleanup();
  });

  it('review: images clears files on direction change', async () => {
    setLocale('en');
    render(ImagesView, { run: async () => undefined });
    const zone = screen.getByRole('button', { name: 'Drop your files here' });

    const event = new Event('drop', { bubbles: true, cancelable: true });
    Object.assign(event, {
      dataTransfer: { files: [new File(['img'], 'photo.png', { type: 'image/png' })] },
    });
    await fireEvent(zone, event);

    expect(screen.getByText('photo.png')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Convert' })).toBeEnabled();

    await fireEvent.click(screen.getByLabelText('PDF → images'));

    expect(screen.queryByText('photo.png')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Convert' })).toBeDisabled();
  });
});
