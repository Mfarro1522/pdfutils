export type ToolIconName =
  | 'merge'
  | 'split'
  | 'organize'
  | 'rotate'
  | 'compress'
  | 'images'
  | 'extract'
  | 'watermark'
  | 'pagenumbers'
  | 'protect'
  | 'unlock'
  | 'metadata'
  | 'office'
  | 'pdfoffice'
  | 'ocr';

export type UiIconName =
  | 'arrowLeft'
  | 'arrowRight'
  | 'arrowUp'
  | 'arrowDown'
  | 'x'
  | 'check'
  | 'alert'
  | 'file'
  | 'upload'
  | 'folder'
  | 'external'
  | 'sun'
  | 'moon'
  | 'contrast'
  | 'terminal'
  | 'gamepad'
  | 'glass'
  | 'paper'
  | 'globe'
  | 'grip'
  | 'shield';

export type IconName = ToolIconName | UiIconName;

const DOC =
  '<path d="M14 3v5h5"/><path d="M14 3H6a1.5 1.5 0 0 0-1.5 1.5v15A1.5 1.5 0 0 0 6 21h12a1.5 1.5 0 0 0 1.5-1.5V8z"/>';

// Minimal stroke icons drawn on a 24x24 grid; rendered by Icon.svelte.
export const icons: Record<IconName, string> = {
  merge:
    '<path d="M15 6V4.5A1.5 1.5 0 0 0 13.5 3h-8A1.5 1.5 0 0 0 4 4.5v12A1.5 1.5 0 0 0 5.5 18H9"/><rect x="9" y="6" width="11" height="15" rx="1.5"/><path d="M14.5 11v5M12 13.5h5"/>',
  split:
    '<path d="M8 3H6a1.5 1.5 0 0 0-1.5 1.5v15A1.5 1.5 0 0 0 6 21h2"/><path d="M16 3h2a1.5 1.5 0 0 1 1.5 1.5v15A1.5 1.5 0 0 1 18 21h-2"/><path d="M12 3v2.5M12 9v2.5M12 15v2.5M12 20v1"/>',
  organize:
    '<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/>',
  rotate: '<path d="M21 12a9 9 0 1 1-2.64-6.36"/><path d="M21 3v5h-5"/>',
  compress:
    '<path d="M4 3h16M4 21h16"/><path d="M12 10V6m0 4-2.5-2.5M12 10l2.5-2.5"/><path d="M12 14v4m0-4-2.5 2.5M12 14l2.5 2.5"/>',
  images:
    '<rect x="3" y="5" width="18" height="14" rx="1.5"/><circle cx="8.5" cy="9.5" r="1.5"/><path d="m5 18 5-5 4 3.5 3-3 4 4.5"/>',
  extract: `${DOC}<path d="M9.5 13.5H21m0 0-2.5-2.5M21 13.5 18.5 16"/>`,
  watermark:
    '<path d="M12 3s6 6.6 6 11a6 6 0 1 1-12 0c0-4.4 6-11 6-11z"/><path d="M9.5 14a2.5 2.5 0 0 0 2.5 2.5"/>',
  pagenumbers:
    '<path d="M9 6h11M9 12h11M9 18h11"/><circle cx="5" cy="6" r="1"/><circle cx="5" cy="12" r="1"/><circle cx="5" cy="18" r="1"/>',
  protect:
    '<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 1 1 8 0v3"/><circle cx="12" cy="15.5" r="1"/>',
  unlock:
    '<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V7a4 4 0 0 1 7.7-1.5"/><circle cx="12" cy="15.5" r="1"/>',
  metadata: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5"/><circle cx="12" cy="8" r="1"/>',
  office: `${DOC}<path d="M9 14h7m0 0-2-2m2 2-2 2"/>`,
  pdfoffice: `${DOC}<path d="M16 14H9m0 0 2-2m-2 2 2 2"/>`,
  ocr: '<path d="M4 8V5.5A1.5 1.5 0 0 1 5.5 4H8M16 4h2.5A1.5 1.5 0 0 1 20 5.5V8M20 16v2.5a1.5 1.5 0 0 1-1.5 1.5H16M8 20H5.5A1.5 1.5 0 0 1 4 18.5V16"/><path d="M8 9.5h8M8 13.5h5"/>',

  arrowLeft: '<path d="M19 12H5m0 0 6-6m-6 6 6 6"/>',
  arrowRight: '<path d="M5 12h14m0 0-6-6m6 6-6 6"/>',
  arrowUp: '<path d="M12 19V5m0 0-6 6m6-6 6 6"/>',
  arrowDown: '<path d="M12 5v14m0 0-6-6m6 6 6-6"/>',
  x: '<path d="M18 6 6 18M6 6l12 12"/>',
  check: '<path d="m5 12.5 4.5 4.5L19 7.5"/>',
  alert:
    '<circle cx="12" cy="12" r="9"/><path d="M12 7.5v5.5"/><circle cx="12" cy="16.5" r="0.75"/>',
  file: DOC,
  upload:
    '<path d="M12 16V5m0 0L7.5 9.5M12 5l4.5 4.5"/><path d="M4 15v3.5A1.5 1.5 0 0 0 5.5 20h13a1.5 1.5 0 0 0 1.5-1.5V15"/>',
  folder:
    '<path d="M3 7.5A1.5 1.5 0 0 1 4.5 6h4.4a1.5 1.5 0 0 1 1.1.5L11.5 8h8a1.5 1.5 0 0 1 1.5 1.5v8a1.5 1.5 0 0 1-1.5 1.5h-15A1.5 1.5 0 0 1 3 17.5z"/>',
  external:
    '<path d="M14 4h6v6M20 4l-9 9"/><path d="M18 14.5v4a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 4 18.5v-11A1.5 1.5 0 0 1 5.5 6h4"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 3v2M12 19v2M3 12h2M19 12h2M5.6 5.6 7 7M17 17l1.4 1.4M5.6 18.4 7 17M17 7l1.4-1.4"/>',
  moon: '<path d="M20 14.5A8.5 8.5 0 0 1 9.5 4a8.5 8.5 0 1 0 10.5 10.5z"/>',
  contrast:
    '<circle cx="12" cy="12" r="9"/><path d="M12 3v18a9 9 0 0 0 0-18z" fill="currentColor"/>',
  terminal:
    '<rect x="3" y="4" width="18" height="16" rx="1.5"/><path d="m7 9 3 3-3 3"/><path d="M12.5 15H17"/>',
  gamepad:
    '<path d="M7.5 7h9A4.5 4.5 0 0 1 21 11.5v3a3 3 0 0 1-5.400 1.800L14.5 15h-5l-1.100 1.300A3 3 0 0 1 3 14.5v-3A4.5 4.5 0 0 1 7.5 7z"/><path d="M8 10v3M6.5 11.5h3"/><circle cx="15" cy="12.5" r="0.75"/><circle cx="17.5" cy="10.5" r="0.75"/>',
  glass:
    '<circle cx="9.5" cy="9.5" r="6.5"/><circle cx="14.5" cy="14.5" r="6.5"/><path d="M6.5 8a3.5 3.5 0 0 1 2-1.800"/>',
  paper: `${DOC}<path d="M8.5 11.5h7M8.5 15h5"/>`,
  globe:
    '<circle cx="12" cy="12" r="9"/><path d="M3 12h18"/><path d="M12 3c2.5 2.5 3.8 5.5 3.8 9s-1.3 6.5-3.8 9c-2.5-2.5-3.8-5.5-3.8-9S9.5 5.5 12 3z"/>',
  grip: '<circle cx="9" cy="6" r="1"/><circle cx="15" cy="6" r="1"/><circle cx="9" cy="12" r="1"/><circle cx="15" cy="12" r="1"/><circle cx="9" cy="18" r="1"/><circle cx="15" cy="18" r="1"/>',
  shield:
    '<path d="M12 3 5 5.5v6c0 4.5 3 7.8 7 9.5 4-1.7 7-5 7-9.5v-6z"/><path d="m9 12 2.2 2.2 4-4.2"/>',
};
