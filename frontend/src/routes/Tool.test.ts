import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { setLocale } from '../lib/i18n/index.svelte';
import Tool from './Tool.svelte';

// The Wails bindings are mocked: this test exercises the Tool shell,
// including the central busy lock, without a running backend.
const runMock = vi.hoisted(() => vi.fn());
vi.mock('../../wailsjs/go/app/App', () => ({
  Run: runMock,
  Tools: vi.fn().mockResolvedValue([{ id: 'merge', available: true }]),
  Externals: vi
    .fn()
    .mockResolvedValue({ ghostscript: false, libreOffice: false, tesseract: false }),
  OpenFile: vi.fn(),
  OpenFolder: vi.fn(),
  SaveImage: vi.fn(),
  PickFiles: vi.fn(),
  ReadFile: vi.fn(),
}));
vi.mock('../../wailsjs/runtime/runtime', () => ({
  OnFileDrop: vi.fn(),
  OnFileDropOff: vi.fn(),
}));

function dropTwoPdfs(): void {
  const zone = screen.getByRole('button', { name: 'Drop your files here' });
  const event = new Event('drop', { bubbles: true, cancelable: true });
  Object.assign(event, {
    dataTransfer: {
      files: [
        new File(['a'], 'a.pdf', { type: 'application/pdf' }),
        new File(['b'], 'b.pdf', { type: 'application/pdf' }),
      ],
    },
  });
  fireEvent(zone, event);
}

describe('Tool shell', () => {
  beforeEach(() => {
    setLocale('en');
    runMock.mockReset();
  });

  afterEach(() => {
    cleanup();
    window.location.hash = '';
  });

  it('ignores a second submit while an operation is running', async () => {
    let release!: (value: { Outputs: string[] }) => void;
    runMock.mockReturnValue(
      new Promise((resolve) => {
        release = resolve;
      }),
    );

    render(Tool, { id: 'merge' });
    dropTwoPdfs();
    await waitFor(() => expect(screen.getByRole('button', { name: 'Merge' })).toBeEnabled());

    const button = screen.getByRole('button', { name: 'Merge' });
    await fireEvent.click(button);
    await fireEvent.click(button);
    await fireEvent.click(button);

    expect(runMock).toHaveBeenCalledTimes(1);

    // The spinner is visible while the operation is pending.
    expect(screen.getByRole('status').textContent).toContain('Processing');

    release({ Outputs: ['/tmp/out.pdf'] });
    await waitFor(() => expect(screen.getByText('out.pdf', { exact: false })).toBeInTheDocument());
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });

  it('shows the error and stays on the view when the run fails', async () => {
    runMock.mockRejectedValue(new Error('boom'));

    render(Tool, { id: 'merge' });
    dropTwoPdfs();
    await waitFor(() => expect(screen.getByRole('button', { name: 'Merge' })).toBeEnabled());

    await fireEvent.click(screen.getByRole('button', { name: 'Merge' }));

    await waitFor(() => expect(screen.getByRole('alert').textContent).toContain('boom'));
    // The view is still there: the next run is possible.
    expect(screen.getByRole('button', { name: 'Merge' })).toBeEnabled();
  });
});
