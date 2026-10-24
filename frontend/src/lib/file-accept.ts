/**
 * Matches a file name (and MIME type when known) against an `accept`
 * pattern list (the same syntax the file input uses): comma-separated
 * extensions (".pdf") or MIME types ("application/pdf", "image/*").
 * The type is empty for Wails paths, where only the extension is
 * known.
 */
export function fileAccepted(name: string, type: string, accept: string): boolean {
  const patterns = accept
    .split(',')
    .map((pattern) => pattern.trim().toLowerCase())
    .filter(Boolean);
  if (patterns.length === 0 || patterns.includes('*')) {
    return true;
  }

  const lowerName = name.toLowerCase();
  const lowerType = type.toLowerCase();
  return patterns.some((pattern) => {
    if (pattern.startsWith('.')) {
      return lowerName.endsWith(pattern);
    }
    if (pattern.endsWith('/*')) {
      return lowerType.startsWith(`${pattern.slice(0, -1)}`);
    }
    return lowerType === pattern;
  });
}
