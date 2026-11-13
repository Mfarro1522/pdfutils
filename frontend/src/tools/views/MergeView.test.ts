import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { setLocale } from '../../lib/i18n/index.svelte';
import MergeView from './MergeView.svelte';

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

describe('MergeView', () => {
  afterEach(() => {
    cleanup();
  });

  it('review: merge keeps duplicates independent', async () => {
    setLocale('en');
    render(MergeView, { run: async () => undefined });
    const zone = screen.getByRole('button', { name: 'Drop your files here' });

    for (const content of ['first', 'second']) {
      const event = new Event('drop', { bubbles: true, cancelable: true });
      Object.assign(event, {
        dataTransfer: { files: [new File([content], 'same.pdf', { type: 'application/pdf' })] },
      });
      await fireEvent(zone, event);
    }

    expect(screen.getAllByText('same.pdf')).toHaveLength(2);
    expect(screen.getByRole('button', { name: 'Merge' })).toBeEnabled();

    const removeButtons = screen.getAllByRole('button', { name: 'Remove: same.pdf' });
    await fireEvent.click(removeButtons[0]!);

    expect(screen.getAllByText('same.pdf')).toHaveLength(1);
    expect(screen.getByRole('button', { name: 'Merge' })).toBeDisabled();
  });
});
