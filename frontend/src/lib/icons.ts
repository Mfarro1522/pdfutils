export type IconName = 'merge' | 'split' | 'organize' | 'rotate' | 'compress' | 'images';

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
};
