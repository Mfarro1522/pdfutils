import { describe, expect, it } from 'vitest';
import { base64ToBytes, bytesToBase64 } from './base64';

describe('base64 transport', () => {
  it('round-trips arbitrary bytes', () => {
    const bytes = new Uint8Array(256);
    for (let i = 0; i < bytes.length; i++) bytes[i] = i;
    expect(base64ToBytes(bytesToBase64(bytes))).toEqual(bytes);
  });

  it('decodes a PDF header correctly', () => {
    // "%PDF-" base64-encoded, the exact shape Wails sends back.
    const bytes = base64ToBytes('JVBERi0');
    expect(Array.from(bytes)).toEqual([0x25, 0x50, 0x44, 0x46, 0x2d]);
    const text = new TextDecoder().decode(bytes);
    expect(text).toBe('%PDF-');
  });

  it('handles large payloads beyond one chunk', () => {
    const bytes = new Uint8Array(50_000).fill(0xab);
    expect(base64ToBytes(bytesToBase64(bytes))).toEqual(bytes);
  });
});
