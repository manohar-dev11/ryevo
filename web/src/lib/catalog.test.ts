import { expect, it } from 'vitest';
import { gamesIn } from './catalog';

it('includes the three library titles and filters by category', () => {
  expect(gamesIn('All games').map((game) => game.title)).toEqual([
    'Tic-Tac-Toe',
    'Four in a Row',
    'Multiplayer Trivia',
  ]);
  expect(gamesIn('Board Games').map((game) => game.id)).toEqual(['tic-tac-toe', 'connect-four']);
  expect(gamesIn('Party Games').map((game) => game.id)).toEqual(['trivia']);
  expect(gamesIn('Backbench Classics').map((game) => game.id)).toEqual(['tic-tac-toe']);
});

it('combines normalized search and category filters without inventing unavailable games', () => {
  expect(gamesIn('Board Games', '  CONNECT    four').map((game) => game.id)).toEqual([
    'connect-four',
  ]);
  expect(gamesIn('Party Games', 'quiz').map((game) => game.id)).toEqual(['trivia']);
  expect(gamesIn('Card Games', 'trivia')).toEqual([]);
});
