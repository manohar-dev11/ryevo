import { expect, it } from 'vitest';
import { gamesIn } from './catalog';

it('includes all thirteen library titles and filters overlapping categories', () => {
  expect(gamesIn('All games').map((game) => game.title)).toEqual([
    'Tic-Tac-Toe',
    'Four in a Row',
    'Multiplayer Trivia',
    'SOS',
    'Dots and Boxes',
    'Rock Paper Scissors',
    'Word Chain',
    'Memory Cards',
    'Typing Race',
    'Chess',
    'Ludo',
    'Draw and Guess',
    'Ramudu Sita',
  ]);
  expect(gamesIn('Board Games').map((game) => game.id)).toEqual([
    'tic-tac-toe',
    'connect-four',
    'sos',
    'dots-and-boxes',
    'chess',
    'ludo',
  ]);
  expect(gamesIn('Party Games').map((game) => game.id)).toEqual([
    'trivia',
    'rock-paper-scissors',
    'ludo',
    'draw-and-guess',
  ]);
  expect(gamesIn('Backbench Classics').map((game) => game.id)).toEqual([
    'tic-tac-toe',
    'sos',
    'dots-and-boxes',
    'rock-paper-scissors',
    'ramudu-sita',
  ]);
  expect(gamesIn('Telugu Childhood Games', 'రాముడు').map((game) => game.id)).toEqual([
    'ramudu-sita',
  ]);
});

it('combines normalized search and category filters without inventing unavailable games', () => {
  expect(gamesIn('Board Games', '  CONNECT    four').map((game) => game.id)).toEqual([
    'connect-four',
  ]);
  expect(gamesIn('Party Games', 'quiz').map((game) => game.id)).toEqual(['trivia']);
  expect(gamesIn('Card Games', 'trivia')).toEqual([]);
});
