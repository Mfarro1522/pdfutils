import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { setLocale } from '../lib/i18n/index.svelte';
import { navigate } from '../lib/router.svelte';
import Tool from './Tool.svelte';

// The Wails bindings are mocked: this test exercises the Tool shell,
// including the central busy lock, without a running backend.
const runMock = vi.hoisted(() => vi.fn());
const cancelMock = vi.hoisted(() => vi.fn().mockResolvedValue(undefined));
vi.mock('../../wailsjs/go/app/App', () => ({
  AbortJob: vi.fn(),
  BeginJob: vi.fn(),
  Cancel: cancelMock,
  ConvertPage: vi.fn(),
  Run: runMock,
  Tools: vi.fn().mockResolvedValue([{ id: 'merge', available: true }]),
  Externals: vi
    .fn()
    .mockResolvedValue({ ghostscript: false, libreOffice: false, tesseract: false }),
  OCRLanguages: vi.fn().mockResolvedValue(['eng', 'spa']),
  OCRPage: vi.fn(),
  OpenFile: vi.fn(),
  OpenFolder: vi.fn(),
  SaveImage: vi.fn(),
  PickFiles: vi.fn(),
}));
vi.mock('../../wailsjs/runtime/runtime', () => ({
  OnFileDrop: vi.fn(),
  OnFileDropOff: vi.fn(),
}));

function dropFiles(files: File[]): void {
  const zone = screen.getByRole('button', { name: 'Drop your files here' });
  const event = new Event('drop', { bubbles: true, cancelable: true });
  Object.assign(event, { dataTransfer: { files } });
  fireEvent(zone, event);
}

function dropTwoPdfs(): void {
  dropFiles([
    new File(['a'], 'a.pdf', { type: 'application/pdf' }),
    new File(['b'], 'b.pdf', { type: 'application/pdf' }),
  ]);
}

describe('Tool shell', () => {
  beforeEach(() => {
    setLocale('en');
    runMock.mockReset();
    cancelMock.mockReset();
    cancelMock.mockResolvedValue(undefined);
    navigate('/tool/merge');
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

  it('review: escape is ignored while busy', async () => {
    let release!: (value: { Outputs: string[] }) => void;
    runMock.mockReturnValue(
      new Promise((resolve) => {
        release = resolve;
      }),
    );

    render(Tool, { id: 'merge' });
    dropTwoPdfs();
    await waitFor(() => expect(screen.getByRole('button', { name: 'Merge' })).toBeEnabled());
    await fireEvent.click(screen.getByRole('button', { name: 'Merge' }));

    expect(screen.getByRole('button', { name: 'Back' })).toBeDisabled();
    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(window.location.hash).toBe('#/tool/merge');

    release({ Outputs: ['/tmp/out.pdf'] });
    await waitFor(() => expect(screen.getByRole('button', { name: 'Back' })).toBeEnabled());
  });

  it('review: escape inside an input does not navigate', async () => {
    navigate('/tool/watermark');
    render(Tool, { id: 'watermark' });
    dropFiles([new File(['a'], 'a.pdf', { type: 'application/pdf' })]);
    const input = await waitFor(() => screen.getByLabelText('Text'));
    input.focus();
    expect(document.activeElement).toBe(input);

    await fireEvent.keyDown(input, { key: 'Escape' });
    expect(window.location.hash).toBe('#/tool/watermark');
    expect(document.activeElement).not.toBe(input);

    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(window.location.hash).toBe('#/');
  });

  it('review: enter runs the primary action', async () => {
    runMock.mockResolvedValue({ Outputs: ['/tmp/out.pdf'] });
    navigate('/tool/watermark');
    render(Tool, { id: 'watermark' });
    dropFiles([new File(['a'], 'a.pdf', { type: 'application/pdf' })]);

    const input = await waitFor(() => screen.getByLabelText('Text'));
    await fireEvent.input(input, { target: { value: 'DRAFT' } });
    input.focus();
    await fireEvent.keyDown(input, { key: 'Enter' });

    await waitFor(() => expect(runMock).toHaveBeenCalledTimes(1));
  });

  it('review: enter on a disabled action does nothing', async () => {
    navigate('/tool/watermark');
    render(Tool, { id: 'watermark' });
    dropFiles([new File(['a'], 'a.pdf', { type: 'application/pdf' })]);

    const input = await waitFor(() => screen.getByLabelText('Text'));
    input.focus();
    await fireEvent.keyDown(input, { key: 'Enter' });

    expect(runMock).not.toHaveBeenCalled();
  });

  it('review: cancel button shows only while busy', async () => {
    let release!: (value: { Outputs: string[] }) => void;
    runMock.mockReturnValue(
      new Promise((resolve) => {
        release = resolve;
      }),
    );

    render(Tool, { id: 'merge' });
    dropTwoPdfs();
    await waitFor(() => expect(screen.getByRole('button', { name: 'Merge' })).toBeEnabled());

    expect(screen.queryByRole('button', { name: 'Cancel' })).not.toBeInTheDocument();

    await fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    const cancelBtn = screen.getByRole('button', { name: 'Cancel' });
    expect(cancelBtn).toBeInTheDocument();

    await fireEvent.click(cancelBtn);
    expect(cancelMock).toHaveBeenCalledTimes(1);

    release({ Outputs: ['/tmp/out.pdf'] });
    await waitFor(() =>
      expect(screen.queryByRole('button', { name: 'Cancel' })).not.toBeInTheDocument(),
    );
  });
});
