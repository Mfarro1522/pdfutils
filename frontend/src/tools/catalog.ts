import type { IconName } from '../lib/icons';
import type { MessageKey } from '../lib/i18n/messages';

export type Category = 'organize' | 'optimize' | 'convert';

export type ToolId = 'merge' | 'split' | 'organize' | 'rotate' | 'compress' | 'images';

export interface ToolDef {
  id: ToolId;
  category: Category;
  icon: IconName;
}

export const categories: Category[] = ['organize', 'optimize', 'convert'];

export const catalog: ToolDef[] = [
  { id: 'merge', category: 'organize', icon: 'merge' },
  { id: 'split', category: 'organize', icon: 'split' },
  { id: 'organize', category: 'organize', icon: 'organize' },
  { id: 'rotate', category: 'organize', icon: 'rotate' },
  { id: 'compress', category: 'optimize', icon: 'compress' },
  { id: 'images', category: 'convert', icon: 'images' },
];

export function toolDef(id: string): ToolDef | undefined {
  return catalog.find((tool) => tool.id === id);
}

export function categoryLabelKey(category: Category): MessageKey {
  return `categories.${category}`;
}

export function toolNameKey(id: ToolId): MessageKey {
  return `tools.${id}.name`;
}

export function toolDescKey(id: ToolId): MessageKey {
  return `tools.${id}.desc`;
}

export function toolActionKey(id: ToolId): MessageKey {
  return `tools.${id}.action`;
}
