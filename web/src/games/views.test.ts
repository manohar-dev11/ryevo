import { expect, it } from 'vitest';
import { parseBoard } from './boardView';
import { parseTrivia } from './triviaView';

it('reads a board projection with valid gravity bounds and missing spectator mark', () => {
  const cells = Array.from({ length: 42 }, (_, index) => (index === 35 ? 1 : 0));
  const board = {
    cells,
    round: 1,
    bestOf: 3,
    wins: [0, 0],
    played: 1,
    last: 35,
    roundWinner: 0,
    paused: false,
  };
  expect(parseBoard(board, 42)).toMatchObject({ last: 35, winning: [], mark: undefined });
  expect(parseBoard({ ...board, last: 42 }, 42)).toBeUndefined();
  expect(parseBoard({ ...board, winning: [42] }, 42)).toBeUndefined();
  expect(parseBoard(board, 9)).toBeUndefined();
});

it('keeps a twelve-player answer projection and requires correct phase-specific fields', () => {
  const standings = Array.from({ length: 12 }, (_, i) => ({
    memberId: String(i),
    name: `Player ${i}`,
    score: 0,
    rank: 1,
  }));
  const quiz = {
    stage: 'answering',
    number: 1,
    total: 5,
    submitted: 1,
    eligible: 12,
    standings,
    prompt: 'Which choice?',
    category: 'General Knowledge',
    choices: ['One', 'Two', 'Three', 'Four'],
    ownChoice: 0,
  };
  expect(parseTrivia(quiz)).toMatchObject({ ownChoice: 0, eligible: 12 });
  const reveal = { correct: 0, explanation: 'One matches.', earned: { '0': 150 } };
  expect(parseTrivia({ ...quiz, reveal })).toBeUndefined();
  expect(parseTrivia({ ...quiz, stage: 'reveal', reveal })).toMatchObject({ correct: 0 });
  expect(parseTrivia({ ...quiz, stage: 'intermission' })).toBeUndefined();
  expect(parseTrivia({ ...quiz, standings: [...standings, standings[0]] })).toBeUndefined();
});
