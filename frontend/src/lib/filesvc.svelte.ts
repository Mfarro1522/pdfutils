// File service: picks and reads files with real absolute paths inside
// Wails (native dialogs and drag & drop), falling back to browser File
// objects during plain `vite dev`.
import { PickFiles } from '../../wailsjs/go/app/App';
import { OnFileDrop, OnFileDropOff } from '../../wailsjs/runtime/runtime';
import { codedError } from './errors';

let nextSeq = 0;

function nextId(): string {
  nextSeq += 1;
  return `file-${nextSeq}`;
}

export interface PickedFile {
  id: string;
  /** Absolute path in Wails; the file name in browser mode. */
  path: string;
  name: string;
  /** -1 when unknown before reading (Wails mode). */
  size: number;
  read: () => Promise<Uint8Array>;
}

export function inWails(): boolean {
  return typeof window !== 'undefined' && !!(window as { go?: unknown }).go;
}

/** Builds the asset-server streaming URL for a local absolute path. */
export function localFileUrl(path: string): string {
  return `/localfile?path=${encodeURIComponent(path)}`;
}

function basename(path: string): string {
  const parts = path.split(/[\\/]/);
  return parts[parts.length - 1] || path;
}

async function readLocalFile(path: string): Promise<Uint8Array> {
  const res = await fetch(localFileUrl(path));
  if (!res.ok) {
    if (res.status === 404) throw codedError('not_found', `${path} (HTTP 404)`);
    throw new Error(`local file fetch failed (HTTP ${res.status})`);
  }
  return new Uint8Array(await res.arrayBuffer());
}

function fromPath(path: string): PickedFile {
  return {
    id: nextId(),
    path,
    name: basename(path),
    size: -1,
    read: () => readLocalFile(path),
  };
}

/** Wraps a browser `File` object into a `PickedFile` with a unique UI id. */
export function fromBrowserFile(file: File): PickedFile {
  return {
    id: nextId(),
    path: file.name,
    name: file.name,
    size: file.size,
    read: async () => new Uint8Array(await file.arrayBuffer()),
  };
}

function acceptToFilters(accept: string): { DisplayName: string; Pattern: string }[] {
  // Plain grouping helper, not reactive state.
  const groups: Record<string, string[]> = {};
  for (const raw of accept.split(',')) {
    const entry = raw.trim().toLowerCase();
    if (!entry.startsWith('.')) continue;
    const ext = entry.replace('.', '');
    const label = ext.toUpperCase();
    groups[label] = [...(groups[label] ?? []), `*.${ext}`];
  }
  const filters = Object.entries(groups).map(([label, patterns]) => ({
    DisplayName: `${label} (${patterns.join(', ')})`,
    Pattern: patterns.join(';'),
  }));
  return filters.length > 0 ? filters : [{ DisplayName: 'All files', Pattern: '*.*' }];
}

/** Opens the native picker in Wails, a hidden input in the browser. */
export function pickFiles(accept: string, multiple = true): Promise<PickedFile[]> {
  if (inWails()) {
    return PickFiles('', acceptToFilters(accept)).then((paths) => paths.map(fromPath));
  }
  return new Promise((resolve) => {
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = accept;
    input.multiple = multiple;
    input.onchange = () => {
      resolve(Array.from(input.files ?? []).map(fromBrowserFile));
      input.remove();
    };
    input.click();
  });
}

type DropHandler = (files: PickedFile[]) => void;

/**
 * Subscribes to file drops. In Wails the native drop target is used
 * (the zone carries `--wails-drop-target: drop`); in the browser the
 * classic drag events on the window are used.
 */
export function onFilesDropped(handler: DropHandler): () => void {
  if (inWails()) {
    OnFileDrop((_x: number, _y: number, paths: string[]) => handler(paths.map(fromPath)), true);
    return () => OnFileDropOff();
  }
  const counter = { depth: 0 };
  const onDragEnter = (e: DragEvent) => {
    if (e.dataTransfer?.types.includes('Files')) counter.depth++;
  };
  const onDrop = (e: DragEvent) => {
    counter.depth = 0;
    const files = Array.from(e.dataTransfer?.files ?? []);
    if (files.length) handler(files.map(fromBrowserFile));
  };
  window.addEventListener('dragenter', onDragEnter);
  window.addEventListener('drop', onDrop);
  return () => {
    window.removeEventListener('dragenter', onDragEnter);
    window.removeEventListener('drop', onDrop);
  };
}
