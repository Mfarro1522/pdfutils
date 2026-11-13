import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { setLocale } from '../lib/i18n/index.svelte';
import type { PickedFile } from '../lib/filesvc.svelte';
import DropZone from './DropZone.svelte';

function zone(): HTMLElement {
  return screen.getByRole('button', { name: 'Drop your files here' });
}

function drop(target: HTMLElement, files: File[]): void {
  const event = new Event('drop', { bubbles: true, cancelable: true });
  Object.assign(event, { dataTransfer: { files } });
  fireEvent(target, event);
}

function picked(file: File): PickedFile {
  return {
    id: `test-${file.name}`,
    path: file.name,
    name: file.name,
    size: file.size,
    read: async () => new Uint8Array(await file.arrayBuffer()),
  };
}

describe('DropZone', () => {
  afterEach(() => {
    cleanup();
  });

  it('renders the drop hint', () => {
    setLocale('en');
    render(DropZone, { onFiles: () => undefined });
    expect(screen.getByText('or click to browse')).toBeInTheDocument();
  });

  it('forwards dropped files', () => {
    setLocale('en');
    const onFiles = vi.fn();
    render(DropZone, { onFiles });
    const file = new File(['bytes'], 'a.pdf', { type: 'application/pdf' });

    drop(zone(), [file]);

    const got = vi.mocked(onFiles).mock.calls[0]?.[0];
    expect(got?.length).toBe(1);
    expect(got?.[0]?.name).toBe('a.pdf');
    expect(got?.[0]?.path).toBe('a.pdf');
  });

  it('rejects dropped files of the wrong type', async () => {
    setLocale('en');
    const onFiles = vi.fn();
    render(DropZone, { onFiles });
    const exe = new File(['bytes'], 'payload.exe', { type: 'application/x-msdownload' });

    drop(zone(), [exe]);

    expect(onFiles).not.toHaveBeenCalled();
    await waitFor(() => expect(screen.getByRole('status')).toBeInTheDocument());
    expect(screen.getByRole('status').textContent).toBe('1 file was ignored due to its type');
  });

  it('keeps valid files and reports how many were ignored', async () => {
    setLocale('en');
    const onFiles = vi.fn();
    render(DropZone, { onFiles });
    const pdf = new File(['bytes'], 'a.pdf', { type: 'application/pdf' });
    const exe = new File(['bytes'], 'payload.exe', { type: 'application/x-msdownload' });
    const jpg = new File(['bytes'], 'b.jpg', { type: 'image/jpeg' });

    drop(zone(), [pdf, exe, jpg]);

    expect(onFiles).toHaveBeenCalledOnce();
    expect(vi.mocked(onFiles).mock.calls[0][0].map((f: PickedFile) => f.name)).toEqual(['a.pdf']);
    await waitFor(() => expect(screen.getByRole('status')).toBeInTheDocument());
    expect(screen.getByRole('status').textContent).toBe('2 files were ignored due to their type');
  });

  it('clears the rejection notice on the next clean drop', async () => {
    setLocale('en');
    render(DropZone, { onFiles: () => undefined });

    drop(zone(), [new File(['bytes'], 'payload.exe', { type: 'application/x-msdownload' })]);
    await waitFor(() => expect(screen.getByRole('status')).toBeInTheDocument());
    drop(zone(), [new File(['bytes'], 'a.pdf', { type: 'application/pdf' })]);
    await waitFor(() => expect(screen.queryByRole('status')).not.toBeInTheDocument());
  });

  it('ignores drops without files', () => {
    setLocale('en');
    const onFiles = vi.fn();
    render(DropZone, { onFiles });

    drop(zone(), []);

    expect(onFiles).not.toHaveBeenCalled();
  });

  it('highlights while dragging', async () => {
    setLocale('en');
    render(DropZone, { onFiles: () => undefined });
    const target = zone();

    await fireEvent.dragOver(target);
    expect(target).toHaveClass('dragging');

    await fireEvent.dragLeave(target);
    expect(target).not.toHaveClass('dragging');
  });

  it('opens the picker with the keyboard (Enter and Space)', async () => {
    setLocale('en');
    render(DropZone, { onFiles: () => undefined });
    const target = zone();
    const browseSpy = vi.fn();
    // The browse path is async and uses pickFiles; spy on the click
    // path instead by stubbing HTMLInputElement.click, which the
    // browser fallback creates dynamically.
    const clickSpy = vi.spyOn(HTMLInputElement.prototype, 'click').mockImplementation(browseSpy);

    target.focus();
    await fireEvent.keyDown(target, { key: 'Enter' });
    await fireEvent.keyDown(target, { key: ' ' });

    expect(browseSpy).toHaveBeenCalledTimes(2);
    clickSpy.mockRestore();
  });

  it('does not open the picker for other keys', async () => {
    setLocale('en');
    render(DropZone, { onFiles: () => undefined });
    const target = zone();
    const clickSpy = vi.spyOn(HTMLInputElement.prototype, 'click');

    await fireEvent.keyDown(target, { key: 'Escape' });

    expect(clickSpy).not.toHaveBeenCalled();
    clickSpy.mockRestore();
    void picked;
  });
});
