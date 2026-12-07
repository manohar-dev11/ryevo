export interface PlatformInfo {
  name: string;
  tagline: string;
  version: string;
  apiVersion: 'v1';
  features: { multiplayer: boolean; alphaAccessRequired?: boolean };
}

export class PlatformError extends Error {
  constructor(
    public readonly kind: 'network' | 'http' | 'invalid',
    public readonly status?: number,
  ) {
    super(`Platform information request failed (${kind}).`);
  }
}

function isPlatformInfo(value: unknown): value is PlatformInfo {
  if (typeof value !== 'object' || value === null) return false;
  const info = value as Record<string, unknown>;
  const features = info.features;

  return (
    typeof info.name === 'string' &&
    typeof info.tagline === 'string' &&
    typeof info.version === 'string' &&
    info.version.length > 0 &&
    info.apiVersion === 'v1' &&
    typeof features === 'object' &&
    features !== null &&
    'multiplayer' in features &&
    typeof features.multiplayer === 'boolean' &&
    (!('alphaAccessRequired' in features) || typeof features.alphaAccessRequired === 'boolean')
  );
}

export async function getPlatformInfo(signal?: AbortSignal, send = fetch): Promise<PlatformInfo> {
  let response: Response;
  try {
    response = await send('/api/v1/info', { headers: { Accept: 'application/json' }, signal });
  } catch (err) {
    if (signal?.aborted) throw err;
    throw new PlatformError('network');
  }
  if (!response.ok) throw new PlatformError('http', response.status);

  let data: unknown;
  try {
    data = await response.json();
  } catch (err) {
    if (signal?.aborted) throw err;
    throw new PlatformError('invalid');
  }
  if (!isPlatformInfo(data)) throw new PlatformError('invalid');
  return data;
}
