import ticArt from '../assets/tic-tac-toe.svg';
import connectArt from '../assets/connect-four.svg';
import triviaArt from '../assets/trivia.svg';

export const categories = [
  'All games',
  'Board Games',
  'Card Games',
  'Party Games',
  'Word and Puzzle Games',
  'Social Deduction',
  'Competitive Games',
  'Entertainment',
  'Backbench Classics',
  'Ryevo Originals',
] as const;
export type Category = (typeof categories)[number];

export interface Game {
  id: string;
  title: string;
  category: Exclude<Category, 'All games'>;
  tags: readonly Exclude<Category, 'All games'>[];
  searchTerms?: string;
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
    category: 'Board Games',
    tags: ['Competitive Games', 'Backbench Classics'],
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
    category: 'Board Games',
    tags: ['Competitive Games'],
    searchTerms: 'Connect Four Connect 4',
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
    category: 'Party Games',
    tags: ['Entertainment', 'Ryevo Originals'],
    searchTerms: 'quiz',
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

export function gamesIn(category: Category, query = ''): readonly Game[] {
  const terms = query.toLowerCase().trim().split(/\s+/);
  return games.filter((game) => {
    if (category !== 'All games' && game.category !== category && !game.tags.includes(category))
      return false;
    const text = `${game.title} ${game.description} ${game.searchTerms ?? ''}`.toLowerCase();
    return terms.every((term) => text.includes(term));
  });
}

export function gameFor(id: string | undefined): Game | undefined {
  return games.find((game) => game.id === id);
}
