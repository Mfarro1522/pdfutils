import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { setLocale } from '../lib/i18n/index.svelte';
import { toolDef, type ToolDef } from '../tools/catalog';
import ToolCard from './ToolCard.svelte';

vi.mock('../../wailsjs/go/app/App', () => ({
  AbortJob: vi.fn(),
  BeginJob: vi.fn(),
  ConvertPage: vi.fn(),
  Externals: vi.fn(),
  OCRLanguages: vi.fn(),
  OCRPage: vi.fn(),
  OpenFile: vi.fn(),
  OpenFolder: vi.fn(),
  Run: vi.fn(),
  SaveImage: vi.fn(),
  Tools: vi.fn(),
}));

describe('ToolCard', () => {
  const tool = toolDef('ocr') as ToolDef;

  beforeEach(() => {
    setLocale('en');
  });

  afterEach(() => {
    cleanup();
  });

  it('names the missing dependency', () => {
    render(ToolCard, { tool, info: { available: false, missing: 'Tesseract' } });

    expect(screen.getByRole('button')).toBeDisabled();
    expect(screen.getByText('Requires Tesseract')).toBeInTheDocument();
  });

  it('does not look unavailable while availability is unknown', () => {
    render(ToolCard, { tool, info: { available: false } });

    expect(screen.getByRole('button')).toBeDisabled();
    expect(screen.getByRole('button')).not.toHaveClass('unavailable');
    expect(screen.queryByText(/Requires/)).not.toBeInTheDocument();
  });

  it('is enabled when available', () => {
    render(ToolCard, { tool, info: { available: true } });

    expect(screen.getByRole('button')).toBeEnabled();
  });
});
