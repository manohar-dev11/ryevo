import ticArt from '../assets/tic-tac-toe.svg';
import connectArt from '../assets/connect-four.svg';
import triviaArt from '../assets/trivia.svg';

export const categories = ['All games', 'Board games', 'Trivia'] as const;
export type Category = (typeof categories)[number];

export interface Game {
  id: string;
  title: string;
  category: Exclude<Category, 'All games'>;
  description: string;
  artwork: string;
  players: string;
}

export const games: readonly Game[] = [
  {
    id: 'tic-tac-toe',
    title: 'Tic-Tac-Toe',
    category: 'Board games',
    description: 'Get three in a row before your opponent does.',
    artwork: ticArt,
    players: '2 players',
  },
  {
    id: 'connect-four',
    title: 'Connect Four',
    category: 'Board games',
    description: 'Drop a piece, block a move, and line up four.',
    artwork: connectArt,
    players: '2 players',
  },
  {
    id: 'trivia',
    title: 'Multiplayer Trivia',
    category: 'Trivia',
    description: 'Answer questions together and see how your scores stack up.',
    artwork: triviaArt,
    players: '2–8 players',
  },
];

export function gamesIn(category: Category): readonly Game[] {
  return category === 'All games' ? games : games.filter((game) => game.category === category);
}
