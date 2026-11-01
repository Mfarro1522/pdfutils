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

export interface ToolDef {
  id: ToolId;
  category: Category;
  icon: IconName;
  /** accept syntax for the DropZone/file picker. */
  accept: string;
  multiple: boolean;
}

export const categories: Category[] = ['organize', 'optimize', 'convert', 'edit', 'security'];

const PDF = '.pdf,application/pdf';
const IMAGES = '.png,.jpg,.jpeg,image/png,image/jpeg';

export const catalog: ToolDef[] = [
  { id: 'merge', category: 'organize', icon: 'merge', accept: PDF, multiple: true },
  { id: 'split', category: 'organize', icon: 'split', accept: PDF, multiple: false },
  { id: 'organize', category: 'organize', icon: 'organize', accept: PDF, multiple: false },
  { id: 'rotate', category: 'organize', icon: 'rotate', accept: PDF, multiple: false },
  { id: 'extract', category: 'organize', icon: 'extract', accept: PDF, multiple: false },
  { id: 'compress', category: 'optimize', icon: 'compress', accept: PDF, multiple: false },
  { id: 'images', category: 'convert', icon: 'images', accept: IMAGES, multiple: true },
  { id: 'office', category: 'convert', icon: 'office', accept: '*', multiple: true },
  { id: 'pdfoffice', category: 'convert', icon: 'pdfoffice', accept: PDF, multiple: false },
  {
    id: 'ocr',
    category: 'convert',
    icon: 'ocr',
    accept: '.pdf,.png,.jpg,.jpeg,.tif,.tiff',
    multiple: true,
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
