import { expect, it } from 'vitest';
import { gamesIn } from './catalog';

it('includes the three library titles and filters by category', () => {
  expect(gamesIn('All games').map((game) => game.title)).toEqual([
    'Tic-Tac-Toe',
    'Four in a Row',
    'Multiplayer Trivia',
  ]);
  expect(gamesIn('Board games').map((game) => game.id)).toEqual(['tic-tac-toe', 'connect-four']);
  expect(gamesIn('Trivia').map((game) => game.id)).toEqual(['trivia']);
});
