import ticArt from '../assets/tic-tac-toe-cover.jpg';
import connectArt from '../assets/four-in-a-row-cover.jpg';
import triviaArt from '../assets/multiplayer-trivia-cover.jpg';

export const categories = ['All games', 'Board games', 'Trivia'] as const;
export type Category = (typeof categories)[number];

export interface Game {
  id: string;
  title: string;
  category: Exclude<Category, 'All games'>;
  description: string;
  artwork: string;
  players: string;
  icon: 'tic' | 'discs' | 'quiz';
  rules: string[];
}

export const games: readonly Game[] = [
  {
    id: 'tic-tac-toe',
    title: 'Tic-Tac-Toe',
    category: 'Board games',
    description: 'Trade Xs and Os on a 3×3 board. Play a quick round or a best-of-five.',
    artwork: ticArt,
    players: '2 players',
    icon: 'tic',
    rules: [
      'Take turns choosing an empty square. Complete a row, column, or diagonal of your marks.',
      'A full board with no line is a draw. A turn timeout awards the round to the other player.',
      'Choose a best-of-one, three, or five series, with an optional turn timer.',
    ],
  },
  {
    id: 'connect-four',
    title: 'Four in a Row',
    category: 'Board games',
    description: 'Drop a disc into one of seven columns and connect four before your rival.',
    artwork: connectArt,
    players: '2 players',
    icon: 'discs',
    rules: [
      'Choose a column. The server drops your disc into its lowest open slot.',
      'Four in a line wins horizontally, vertically, or diagonally. A full board without a line is a draw.',
      'Choose a best-of-one, three, or five series, with an optional turn timer.',
    ],
  },
  {
    id: 'trivia',
    title: 'Multiplayer Trivia',
    category: 'Trivia',
    description: 'Lock in answers across eight categories. Correct answers earn a speed bonus.',
    artwork: triviaArt,
    players: '2–12 players',
    icon: 'quiz',
    rules: [
      'Lock one answer before the timer expires. Everyone sees the explanation at reveal.',
      'Correct answers earn 100 points plus up to 50 for speed. Misses and incorrect answers score zero.',
      'Choose the category, difficulty, and timing. When selecting one category and difficulty, choose five questions.',
    ],
  },
];

export function gamesIn(category: Category): readonly Game[] {
  return category === 'All games' ? games : games.filter((game) => game.category === category);
}

export function gameFor(id: string | undefined): Game | undefined {
  return games.find((game) => game.id === id);
}
