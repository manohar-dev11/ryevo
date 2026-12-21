export type Cue =
  | 'tap'
  | 'join'
  | 'start'
  | 'move'
  | 'reveal'
  | 'warn'
  | 'victory'
  | 'defeat'
  | 'finish'
  | 'chess-capture'
  | 'chess-castle'
  | 'chess-check'
  | 'chess-promotion'
  | 'chess-illegal';

export type SoundSettings = { enabled: boolean; volume: number };
const preferenceKey = 'ryevo.game-sound';
const defaults: SoundSettings = { enabled: false, volume: 55 };
const notes: Record<Cue, readonly number[]> = {
  tap: [330],
  join: [440, 587],
  start: [392, 494, 659],
  move: [392],
  reveal: [523, 659],
  warn: [440, 440],
  victory: [494, 659, 784],
  defeat: [392, 294],
  finish: [392, 523],
  'chess-capture': [270, 210],
  'chess-castle': [392, 294],
  'chess-check': [587, 523],
  'chess-promotion': [523, 698, 784],
  'chess-illegal': [220, 185],
};

export function readSoundSettings(read: () => string | null): SoundSettings {
  try {
    const raw = read();
    if (raw === 'on') return { ...defaults, enabled: true };
    if (!raw) return { ...defaults };
    const item: unknown = JSON.parse(raw);
    if (
      item &&
      typeof item === 'object' &&
      'enabled' in item &&
      'volume' in item &&
      typeof item.enabled === 'boolean' &&
      typeof item.volume === 'number' &&
      Number.isInteger(item.volume) &&
      item.volume >= 0 &&
      item.volume <= 100
    )
      return { enabled: item.enabled, volume: item.volume };
  } catch {
    // Storage may be blocked or contain an older preference.
  }
  return { ...defaults };
}

export function createGameAudio() {
  let settings = readSoundSettings(() => localStorage.getItem(preferenceKey));
  let context: AudioContext | undefined;
  let master: GainNode | undefined;
  let lastTap = -Infinity;

  function unlock() {
    if (!settings.enabled || settings.volume === 0 || typeof AudioContext === 'undefined') return;
    try {
      if (!context) {
        context = new AudioContext();
        master = context.createGain();
        master.gain.value = settings.volume / 100;
        master.connect(context.destination);
      }
      if (context.state === 'suspended') void context.resume().catch(() => {});
    } catch {
      // The app continues with visual feedback if audio cannot start.
    }
  }

  return {
    settings: () => settings,
    configure(next: SoundSettings) {
      settings = next;
      try {
        localStorage.setItem(preferenceKey, JSON.stringify(next));
      } catch {
        // In-memory settings still apply for this page.
      }
      if (master) master.gain.value = next.enabled ? next.volume / 100 : 0;
      unlock();
    },
    unlock,
    play(cue: Cue, volume = 1) {
      if (volume <= 0) return;
      if (!settings.enabled || !settings.volume || context?.state !== 'running' || !master) return;
      const audio = context;
      const output = master;
      const from = audio.currentTime;
      if (cue === 'tap') {
        if (from - lastTap < 0.08) return;
        lastTap = from;
      }
      notes[cue].forEach((frequency, index) => {
        const tone = audio.createOscillator();
        const envelope = audio.createGain();
        const start = from + index * 0.068;
        const end = start + (cue === 'tap' ? 0.05 : 0.11);
        tone.frequency.value = frequency;
        envelope.gain.setValueAtTime(0.001, start);
        envelope.gain.exponentialRampToValueAtTime(
          Math.max(0.002, (cue === 'tap' ? 0.025 : 0.065) * Math.min(1, volume)),
          start + 0.012,
        );
        envelope.gain.exponentialRampToValueAtTime(0.001, end);
        tone.connect(envelope).connect(output);
        tone.onended = () => {
          tone.disconnect();
          envelope.disconnect();
        };
        tone.start(start);
        tone.stop(end);
      });
    },
    close() {
      if (context && context.state !== 'closed') void context.close().catch(() => {});
      context = undefined;
      master = undefined;
    },
  };
}
