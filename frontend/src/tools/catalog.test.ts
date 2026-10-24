import { describe, expect, it } from 'vitest';
import { icons } from '../lib/icons';
import { i18n, t } from '../lib/i18n/index.svelte';
import type { Locale } from '../lib/i18n/messages';
import {
  catalog,
  categories,
  toolActionKey,
  toolDef,
  toolDescKey,
  toolNameKey,
  toolSuffixKey,
  type ToolId,
} from './catalog';

describe('catalog', () => {
  it('has unique tool ids', () => {
    const ids = catalog.map((tool) => tool.id);
    expect(new Set(ids).size).toBe(ids.length);
  });

  it('only uses known categories', () => {
    for (const tool of catalog) {
      expect(categories).toContain(tool.category);
    }
  });

  it('every tool has an icon', () => {
    for (const tool of catalog) {
      expect(Object.keys(icons)).toContain(tool.icon);
    }
  });

  it('resolves tool definitions by id', () => {
    expect(toolDef('merge')?.icon).toBe('merge');
    expect(toolDef('nope')).toBeUndefined();
  });

  it('has name, description, action and suffix for every tool in every locale', () => {
    for (const locale of ['es', 'en'] as Locale[]) {
      i18n.locale = locale;
      for (const tool of catalog) {
        const id = tool.id as ToolId;
        expect(t(toolNameKey(id)).trim(), `${locale}:${id}.name`).not.toBe('');
        expect(t(toolDescKey(id)).trim(), `${locale}:${id}.desc`).not.toBe('');
        expect(t(toolActionKey(id)).trim(), `${locale}:${id}.action`).not.toBe('');
        expect(t(toolSuffixKey(id)).trim(), `${locale}:${id}.suffix`).not.toBe('');
        expect(t(toolSuffixKey(id)), `${locale}:${id}.suffix`).not.toMatch(/\s/);
      }
    }
  });

  it('suffices stay filesystem-safe', () => {
    for (const tool of catalog) {
      expect(t(toolSuffixKey(tool.id))).not.toMatch(/[/\\]/);
    }
  });
});
