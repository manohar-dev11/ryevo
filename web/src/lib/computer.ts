import { record } from './match';

export const difficulties = ['easy', 'medium', 'hard', 'expert'] as const;
export type Difficulty = (typeof difficulties)[number];

export interface ComputerSettings {
  name?: string;
  difficulty: Difficulty;
  delayMs: number;
}

export const difficultyLabel: Record<Difficulty, string> = {
  easy: 'Easy',
  medium: 'Medium',
  hard: 'Hard',
  expert: 'Expert',
};

export function readComputer(value: unknown): ComputerSettings | undefined {
  const computer = record(value);
  const difficulty = difficulties.find((level) => level === computer?.difficulty);
  if (
    !computer ||
    !difficulty ||
    typeof computer.name !== 'string' ||
    typeof computer.delayMs !== 'number' ||
    !Number.isInteger(computer.delayMs) ||
    computer.delayMs < 50 ||
    computer.delayMs > 2500
  )
    return undefined;
  return { name: computer.name, difficulty, delayMs: computer.delayMs };
}
