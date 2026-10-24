/**
 * Matches a file against an `accept` pattern list (the same syntax the
 * file input uses): comma-separated extensions (".pdf") or MIME types
 * ("application/pdf", "image/*"). Used by both the drop zone and the
 * file picker so neither entry can let through files the tool rejects.
 */
export function fileAccepted(file: File, accept: string): boolean {
  const patterns = accept
    .split(',')
    .map((pattern) => pattern.trim().toLowerCase())
    .filter(Boolean);
  if (patterns.length === 0) {
    return true;
  }

  const name = file.name.toLowerCase();
  const type = file.type.toLowerCase();
  return patterns.some((pattern) => {
    if (pattern.startsWith('.')) {
      return name.endsWith(pattern);
    }
    if (pattern.endsWith('/*')) {
      return type.startsWith(`${pattern.slice(0, -1)}`);
    }
    return type === pattern;
  });
}
