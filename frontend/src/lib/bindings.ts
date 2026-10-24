import { Tools } from '../../wailsjs/go/app/App';

export type AvailabilityMap = Record<string, boolean>;

// Queries the registry through the Wails binding. Outside the Wails
// runtime (plain browser, unit tests) the call rejects and every tool
// stays marked as unavailable.
export async function toolsAvailability(): Promise<AvailabilityMap> {
  const infos = await Tools();
  return Object.fromEntries(infos.map((info) => [info.id, info.available]));
}
