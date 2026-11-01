export type IconName =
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

// Minimal stroke icons drawn on a 24x24 grid; rendered by Icon.svelte.
export const icons: Record<IconName, string> = {
  merge:
    '<rect x="4" y="3" width="11" height="15" rx="1.5"/><rect x="9" y="6" width="11" height="15" rx="1.5"/>',
  split:
    '<rect x="3" y="3" width="7" height="18" rx="1.5"/><rect x="14" y="3" width="7" height="18" rx="1.5"/><path d="M10 12h4m0 0-1.5-1.5M14 12l-1.5 1.5"/>',
  organize:
    '<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/>',
  rotate: '<path d="M21 12a9 9 0 1 1-2.64-6.36"/><path d="M21 3v5h-5"/>',
  compress:
    '<path d="M4 3h16M4 21h16"/><path d="M12 10V6m0 0-2.5 2.5M12 6l2.5 2.5"/><path d="M12 14v4m0 0-2.5-2.5M12 18l2.5-2.5"/>',
  images:
    '<rect x="3" y="5" width="18" height="14" rx="1.5"/><circle cx="8.5" cy="9.5" r="1.5"/><path d="m5 18 5-5 4 3.5 3-3 4 4.5"/>',
  extract:
    '<path d="M14 3v5h5"/><path d="M14 3H6a1.5 1.5 0 0 0-1.5 1.5v15A1.5 1.5 0 0 0 6 21h12a1.5 1.5 0 0 0 1.5-1.5V8z"/><path d="M9.5 13.5H21m0 0-2.5-2.5M21 13.5 18.5 16"/>',
  watermark:
    '<path d="M12 3s6 6.6 6 11a6 6 0 1 1-12 0c0-4.4 6-11 6-11z"/><path d="M9.5 14a2.5 2.5 0 0 0 2.5 2.5"/>',
  pagenumbers:
    '<path d="M9 6h11M9 12h11M9 18h11"/><circle cx="5" cy="6" r="1"/><circle cx="5" cy="12" r="1"/><circle cx="5" cy="18" r="1"/>',
  protect:
    '<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 1 1 8 0v3"/><circle cx="12" cy="15.5" r="1"/>',
  unlock:
    '<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V7a4 4 0 0 1 7.7-1.5"/><circle cx="12" cy="15.5" r="1"/>',
  metadata: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5"/><circle cx="12" cy="8" r="1"/>',
  office:
    '<path d="M14 3v5h5"/><path d="M14 3H6a1.5 1.5 0 0 0-1.5 1.5v15A1.5 1.5 0 0 0 6 21h12a1.5 1.5 0 0 0 1.5-1.5V8z"/><path d="M9 14h7m0 0-2-2m2 2-2 2"/>',
  pdfoffice:
    '<path d="M14 3v5h5"/><path d="M14 3H6a1.5 1.5 0 0 0-1.5 1.5v15A1.5 1.5 0 0 0 6 21h12a1.5 1.5 0 0 0 1.5-1.5V8z"/><path d="M16 14H9m0 0 2-2m-2 2 2 2"/>',
  ocr: '<path d="M4 8V5.5A1.5 1.5 0 0 1 5.5 4H8M16 4h2.5A1.5 1.5 0 0 1 20 5.5V8M20 16v2.5a1.5 1.5 0 0 1-1.5 1.5H16M8 20H5.5A1.5 1.5 0 0 1 4 18.5V16"/><path d="M8 9.5h8M8 13.5h5"/>',
};
