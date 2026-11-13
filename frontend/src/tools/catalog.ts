import type { IconName } from '../lib/icons';
import type { MessageKey } from '../lib/i18n/messages';

export type Category = 'organize' | 'optimize' | 'convert' | 'edit' | 'security';

export type ToolId =
  | 'merge'
  | 'split'
  | 'compress'
  | 'rotate'
  | 'organize'
  | 'extract'
  | 'images'
  | 'office'
  | 'pdfoffice'
  | 'ocr'
  | 'watermark'
  | 'pagenumbers'
  | 'metadata'
  | 'protect'
  | 'unlock';

export interface AcceptSpec {
  /** accept syntax for the DropZone/file picker. */
  accept: string;
  multiple: boolean;
}

export interface ToolDef extends AcceptSpec {
  id: ToolId;
  category: Category;
  icon: IconName;
  /** Alternative input specs for modes that accept different file types. */
  variants?: Record<string, AcceptSpec>;
}

export const categories: Category[] = ['organize', 'optimize', 'convert', 'edit', 'security'];

const PDF = '.pdf,application/pdf';
const IMAGES = '.png,.jpg,.jpeg,image/png,image/jpeg';
const OCR_IMAGES = '.png,.jpg,.jpeg,.tif,.tiff,image/png,image/jpeg,image/tiff';
const OCR_ALL = `${PDF},${OCR_IMAGES}`;

export const catalog: ToolDef[] = [
  { id: 'merge', category: 'organize', icon: 'merge', accept: PDF, multiple: true },
  { id: 'split', category: 'organize', icon: 'split', accept: PDF, multiple: false },
  { id: 'organize', category: 'organize', icon: 'organize', accept: PDF, multiple: false },
  { id: 'rotate', category: 'organize', icon: 'rotate', accept: PDF, multiple: false },
  { id: 'extract', category: 'organize', icon: 'extract', accept: PDF, multiple: false },
  { id: 'compress', category: 'optimize', icon: 'compress', accept: PDF, multiple: false },
  {
    id: 'images',
    category: 'convert',
    icon: 'images',
    accept: IMAGES,
    multiple: true,
    variants: {
      toPdf: { accept: IMAGES, multiple: true },
      toImages: { accept: PDF, multiple: false },
    },
  },
  { id: 'office', category: 'convert', icon: 'office', accept: '*', multiple: true },
  { id: 'pdfoffice', category: 'convert', icon: 'pdfoffice', accept: PDF, multiple: false },
  {
    id: 'ocr',
    category: 'convert',
    icon: 'ocr',
    accept: OCR_ALL,
    multiple: true,
    variants: {
      all: { accept: OCR_ALL, multiple: true },
      images: { accept: OCR_IMAGES, multiple: true },
      pdf: { accept: PDF, multiple: false },
    },
  },
  { id: 'watermark', category: 'edit', icon: 'watermark', accept: PDF, multiple: false },
  { id: 'pagenumbers', category: 'edit', icon: 'pagenumbers', accept: PDF, multiple: false },
  { id: 'metadata', category: 'edit', icon: 'metadata', accept: PDF, multiple: false },
  { id: 'protect', category: 'security', icon: 'protect', accept: PDF, multiple: false },
  { id: 'unlock', category: 'security', icon: 'unlock', accept: PDF, multiple: false },
];

export function toolDef(id: string): ToolDef | undefined {
  return catalog.find((tool) => tool.id === id);
}

/** Resolves the input accept/multiple specification for a tool and optional mode variant. */
export function toolAccept(id: ToolId, variant?: string): AcceptSpec {
  const def = catalog.find((tool) => tool.id === id);
  if (!def) return { accept: '*', multiple: true };
  if (variant && def.variants?.[variant]) return def.variants[variant];
  return { accept: def.accept, multiple: def.multiple };
}

export function categoryLabelKey(category: Category): MessageKey {
  return `categories.${category}`;
}

type ToolMessageKey<Leaf extends string> = MessageKey & `tools.${ToolId}.${Leaf}`;

export function toolNameKey(id: ToolId): ToolMessageKey<'name'> {
  return `tools.${id}.name`;
}

export function toolDescKey(id: ToolId): ToolMessageKey<'desc'> {
  return `tools.${id}.desc`;
}

export function toolActionKey(id: ToolId): ToolMessageKey<'action'> {
  return `tools.${id}.action`;
}

export function toolSuffixKey(id: ToolId): ToolMessageKey<'suffix'> {
  return `tools.${id}.suffix`;
}
