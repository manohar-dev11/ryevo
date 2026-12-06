export type Theme = 'dark' | 'light';
export const themeKey = 'ryevo-theme';

export function readTheme(read: () => string | null): Theme {
  try {
    return read() === 'light' ? 'light' : 'dark';
  } catch {
    return 'dark';
  }
}

export function toggleTheme(current: Theme, persist: (theme: Theme) => void): Theme {
  const next = current === 'dark' ? 'light' : 'dark';
  try {
    persist(next);
  } catch {
    // The current page can still change themes when storage is blocked.
  }
  return next;
}
