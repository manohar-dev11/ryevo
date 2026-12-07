export type Cue = 'move' | 'reveal' | 'finish';

const preferenceKey = 'ryevo.game-sound';
const notes: Record<Cue, readonly number[]> = {
  move: [392],
  reveal: [523.25, 659.25],
  finish: [392, 523.25, 659.25],
};

export function soundPreference() {
  try {
    return localStorage.getItem(preferenceKey) === 'on';
  } catch {
    return false;
  }
}

export function createGameAudio() {
  let context: AudioContext | undefined;
  let enabled = false;

  function unlock() {
    if (!enabled || typeof AudioContext === 'undefined') return;
    try {
      context ??= new AudioContext();
      if (context.state === 'suspended') void context.resume().catch(() => {});
    } catch {
      // The game remains usable when audio output is unavailable.
    }
  }

  return {
    restore() {
      enabled = soundPreference();
      return enabled;
    },
    toggle() {
      enabled = !enabled;
      try {
        localStorage.setItem(preferenceKey, enabled ? 'on' : 'off');
      } catch {
        // In-memory preference is available even when storage is blocked.
      }
      if (enabled) unlock();
      if (!enabled && context?.state === 'running') void context.suspend().catch(() => {});
      return enabled;
    },
    unlock,
    play(cue: Cue) {
      if (!enabled || !context || context.state !== 'running') return;
      const audio = context;
      const from = audio.currentTime;
      notes[cue].forEach((frequency, index) => {
        const tone = audio.createOscillator();
        const volume = audio.createGain();
        const start = from + index * 0.065;
        const end = start + 0.1;
        tone.frequency.value = frequency;
        volume.gain.setValueAtTime(0.001, start);
        volume.gain.exponentialRampToValueAtTime(0.045, start + 0.015);
        volume.gain.exponentialRampToValueAtTime(0.001, end);
        tone.connect(volume).connect(audio.destination);
        tone.onended = () => {
          tone.disconnect();
          volume.disconnect();
        };
        tone.start(start);
        tone.stop(end);
      });
    },
    close() {
      if (context && context.state !== 'closed') void context.close().catch(() => {});
      context = undefined;
    },
  };
}
