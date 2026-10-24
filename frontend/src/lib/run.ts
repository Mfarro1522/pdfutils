// Typed wrappers around the generated Wails bindings.
import { Externals, OpenFile, OpenFolder, Run, SaveImage, Tools } from '../../wailsjs/go/app/App';
import { app } from '../../wailsjs/go/models';
import { bytesToBase64 } from './base64';

export type ToolResult = {
  Outputs: string[];
  Info?: Record<string, unknown>;
};

export type AvailabilityInfo = {
  available: boolean;
  missing?: string;
};

export function runTool(
  toolId: string,
  inputs: string[],
  suffix: string,
  options: Record<string, unknown>,
): Promise<ToolResult> {
  return Run(toolId, { Inputs: inputs, Suffix: suffix, Options: options });
}

// The generated declaration types the payload as number[], but Wails
// actually transports []byte as a base64 string; alias the real shape.
const saveImageBinding = SaveImage as unknown as (
  input: string,
  suffix: string,
  format: string,
  index: number,
  base64: string,
) => Promise<ToolResult>;

/**
 * Saves one rendered page next to the source PDF; call per page with a
 * 1-based index. The bytes travel as base64 (Wails []byte contract).
 */
export function saveImage(
  input: string,
  suffix: string,
  format: 'png' | 'jpg',
  index: number,
  bytes: Uint8Array,
): Promise<ToolResult> {
  return saveImageBinding(input, suffix, format, index, bytesToBase64(bytes));
}

export async function toolsAvailability(): Promise<Record<string, AvailabilityInfo>> {
  const infos: app.ToolInfo[] = await Tools();
  return Object.fromEntries(
    infos.map((info) => [info.id, { available: info.available, missing: info.missing }]),
  );
}

export async function ghostscriptAvailable(): Promise<boolean> {
  // Tool availability cannot answer this: compress works without gs.
  const externals = await Externals();
  return externals.ghostscript;
}

export { OpenFile, OpenFolder };
