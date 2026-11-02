import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { setLocale } from '../../lib/i18n/index.svelte';
import WatermarkView from './WatermarkView.svelte';

const runMock = vi.hoisted(() => vi.fn());
vi.mock('../../../wailsjs/go/app/App', () => ({
  AbortJob: vi.fn(),
  BeginJob: vi.fn(),
  ConvertPage: vi.fn(),
  Externals: vi.fn(),
  OCRLanguages: vi.fn(),
  OCRPage: vi.fn(),
  OpenFile: vi.fn(),
  OpenFolder: vi.fn(),
  PickFiles: vi.fn(),
  ReadFile: vi.fn(),
  Run: runMock,
  SaveImage: vi.fn(),
  Tools: vi.fn(),
}));
vi.mock('../../../wailsjs/runtime/runtime', () => ({
  OnFileDrop: vi.fn(),
  OnFileDropOff: vi.fn(),
}));

async function loadFile(): Promise<void> {
  const event = new Event('drop', { bubbles: true, cancelable: true });
  Object.assign(event, {
    dataTransfer: { files: [new File(['a'], 'a.pdf', { type: 'application/pdf' })] },
  });
  fireEvent(screen.getByRole('button', { name: 'Drop your files here' }), event);
  await waitFor(() => expect(screen.getByLabelText('Diagonal')).toBeInTheDocument());
}

describe('WatermarkView', () => {
  beforeEach(() => {
    setLocale('en');
    runMock.mockReset();
    runMock.mockResolvedValue({ Outputs: [] });
  });

  afterEach(() => {
    cleanup();
  });

  function renderView(): void {
    render(WatermarkView, {
      run: async (fn: () => Promise<unknown>) => {
        await fn();
      },
    });
  }

  it('preselects the diagonal style', async () => {
    renderView();
    await loadFile();
    expect(screen.getByLabelText('Diagonal')).toBeChecked();
  });

  it('sends the style as a boolean so the backend can read it', async () => {
    renderView();
    await loadFile();
    await fireEvent.click(screen.getByLabelText('Centered'));
    await fireEvent.input(screen.getByLabelText('Text'), { target: { value: 'DRAFT' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Stamp' }));

    expect(runMock.mock.calls[0]?.[1].Options.diagonal).toBe(false);
  });
});
