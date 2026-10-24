import { describe, expect, it } from 'vitest';
import { fileAccepted } from './file-accept';

function file(name: string, type: string): File {
  return new File(['bytes'], name, { type });
}

describe('fileAccepted', () => {
  it('matches by extension', () => {
    expect(fileAccepted(file('a.pdf', ''), '.pdf')).toBe(true);
    expect(fileAccepted(file('a.PDF', ''), '.pdf')).toBe(true);
    expect(fileAccepted(file('a.exe', ''), '.pdf')).toBe(false);
    expect(fileAccepted(file('a.pdf.exe', ''), '.pdf')).toBe(false);
  });

  it('matches by MIME type', () => {
    expect(fileAccepted(file('a.pdf', 'application/pdf'), 'application/pdf')).toBe(true);
    expect(fileAccepted(file('a.bin', 'application/octet-stream'), 'application/pdf')).toBe(false);
  });

  it('matches MIME wildcards', () => {
    expect(fileAccepted(file('a.png', 'image/png'), 'image/*')).toBe(true);
    expect(fileAccepted(file('a.pdf', 'application/pdf'), 'image/*')).toBe(false);
  });

  it('accepts mixed pattern lists (the DropZone default)', () => {
    const accept = '.pdf,application/pdf';
    expect(fileAccepted(file('a.pdf', 'application/pdf'), accept)).toBe(true);
    expect(fileAccepted(file('a.pdf', ''), accept)).toBe(true);
    expect(fileAccepted(file('payload.exe', 'application/x-msdownload'), accept)).toBe(false);
    expect(fileAccepted(file('payload.exe', ''), accept)).toBe(false);
  });

  it('accepts everything when the list is empty', () => {
    expect(fileAccepted(file('a.xyz', ''), '')).toBe(true);
  });
});
