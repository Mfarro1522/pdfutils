import { describe, expect, it } from 'vitest';
import { fileAccepted } from './file-accept';

describe('fileAccepted', () => {
  it('matches by extension', () => {
    expect(fileAccepted('a.pdf', '', '.pdf')).toBe(true);
    expect(fileAccepted('a.PDF', '', '.pdf')).toBe(true);
    expect(fileAccepted('a.exe', '', '.pdf')).toBe(false);
    expect(fileAccepted('a.pdf.exe', '', '.pdf')).toBe(false);
  });

  it('matches by MIME type', () => {
    expect(fileAccepted('a.pdf', 'application/pdf', 'application/pdf')).toBe(true);
    expect(fileAccepted('a.bin', 'application/octet-stream', 'application/pdf')).toBe(false);
  });

  it('matches MIME wildcards', () => {
    expect(fileAccepted('a.png', 'image/png', 'image/*')).toBe(true);
    expect(fileAccepted('a.pdf', 'application/pdf', 'image/*')).toBe(false);
  });

  it('accepts mixed pattern lists (the DropZone default)', () => {
    const accept = '.pdf,application/pdf';
    expect(fileAccepted('a.pdf', 'application/pdf', accept)).toBe(true);
    expect(fileAccepted('a.pdf', '', accept)).toBe(true);
    expect(fileAccepted('payload.exe', 'application/x-msdownload', accept)).toBe(false);
    expect(fileAccepted('payload.exe', '', accept)).toBe(false);
  });

  it('accepts everything for empty lists and wildcards', () => {
    expect(fileAccepted('a.xyz', '', '')).toBe(true);
    expect(fileAccepted('anything.txt', '', '*')).toBe(true);
  });
});
