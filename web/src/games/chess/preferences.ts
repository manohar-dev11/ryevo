export const themes = {
  'Classic Green': ['#e9ead4', '#689477', '#efc14f', '#234d3b'],
  'Tournament Wood': ['#f2d9b1', '#a57554', '#ffd062', '#512b19'],
  'Ocean Blue': ['#deecf4', '#5189a6', '#ffd06d', '#174557'],
  Midnight: ['#929bb5', '#4b5876', '#ffc768', '#202941'],
  'Ryevo Indigo': ['#ded9f6', '#7666a0', '#f8c96f', '#362364'],
  Slate: ['#e4e7ea', '#778392', '#ffce5c', '#344455'],
  'Classic Brown': ['#efdbb3', '#ad7f5f', '#f5cf72', '#503424'],
} as const;
export type Theme = keyof typeof themes;
export type Preferences = {
  theme: Theme;
  pieces: 'Classic' | 'Modern';
  orientation: 'auto' | 'white' | 'black';
  coordinates: boolean;
  animation: boolean;
  speed: number;
  legal: boolean;
  last: boolean;
  sound: boolean;
  volume: number;
  premove: boolean;
  autoQueen: boolean;
  confirmResign: boolean;
  confirmDraw: boolean;
};
export const preferenceKey = 'ryevo.chess.preferences.v1';
export const defaults: Preferences = {
  theme: 'Classic Green',
  pieces: 'Classic',
  orientation: 'auto',
  coordinates: true,
  animation: true,
  speed: 160,
  legal: true,
  last: true,
  sound: true,
  volume: 55,
  premove: false,
  autoQueen: false,
  confirmResign: true,
  confirmDraw: false,
};
export function preferences(): Preferences {
  try {
    const saved: unknown = JSON.parse(localStorage.getItem(preferenceKey) ?? 'null');
    const result = { ...defaults };
    if (!saved || typeof saved !== 'object') return result;
    const old = saved as Record<string, unknown>;
    if (typeof old.theme === 'string' && Object.hasOwn(themes, old.theme))
      result.theme = old.theme as Theme;
    if (old.pieces === 'Classic' || old.pieces === 'Modern') result.pieces = old.pieces;
    if (old.orientation === 'auto' || old.orientation === 'white' || old.orientation === 'black')
      result.orientation = old.orientation;
    for (const key of [
      'coordinates',
      'animation',
      'legal',
      'last',
      'sound',
      'premove',
      'autoQueen',
      'confirmResign',
      'confirmDraw',
    ] as const) {
      if (typeof old[key] === 'boolean') result[key] = old[key];
    }
    if (typeof old.speed === 'number' && old.speed >= 80 && old.speed <= 350)
      result.speed = old.speed;
    if (typeof old.volume === 'number' && old.volume >= 0 && old.volume <= 100)
      result.volume = old.volume;
    return result;
  } catch {
    return { ...defaults };
  }
}
export function savePreferences(value: Preferences) {
  try {
    localStorage.setItem(preferenceKey, JSON.stringify(value));
  } catch {
    /* Storage can be unavailable. */
  }
}
