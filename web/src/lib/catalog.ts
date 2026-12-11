import ticArt from '../assets/tic-tac-toe.svg';
import connectArt from '../assets/connect-four.svg';
import triviaArt from '../assets/trivia.svg';
import sosArt from '../assets/sos.svg';
import dotsArt from '../assets/dots-and-boxes.svg';
import rpsArt from '../assets/rock-paper-scissors.svg';

import phaseArt0 from '../assets/word-chain.svg';
import phaseArt1 from '../assets/memory-cards.svg';
import phaseArt2 from '../assets/typing-race.svg';

export const categories = [
  'All games',
  'Board Games',
  'Card Games',
  'Memory and Brain Games',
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
  {
    id: 'sos',
    title: 'SOS',
    category: 'Backbench Classics',
    tags: ['Board Games', 'Word and Puzzle Games'],
    description:
      'Write S and O on graph paper, link three letters, and keep the pencil when you score.',
    artwork: sosArt,
    players: '2–4 players',
    icon: 'tic',
    rules: [
      'Place S or O in any empty square. Each new horizontal, vertical, or diagonal SOS earns one point.',
      'In Classic, scoring earns another turn. Fill the board and finish with the most points.',
      'In Quick, the first SOS wins. If the board fills without an SOS, the match is a draw.',
    ],
  },
  {
    id: 'dots-and-boxes',
    title: 'Dots and Boxes',
    category: 'Backbench Classics',
    tags: ['Board Games', 'Competitive Games'],
    description: 'Connect dots and claim boxes. One edge can close two boxes at once.',
    artwork: dotsArt,
    players: '2–4 players',
    icon: 'tic',
    rules: [
      'Draw a horizontal or vertical edge between adjacent dots.',
      'Claim every box you close. Score one point per box and draw again after scoring.',
      'The most boxes wins. Board settings count columns and rows of boxes.',
    ],
  },
  {
    id: 'rock-paper-scissors',
    title: 'Rock Paper Scissors',
    category: 'Backbench Classics',
    tags: ['Party Games', 'Competitive Games'],
    searchTerms: 'RPS',
    description: 'Lock in a secret choice and reveal together across a quick series.',
    artwork: rpsArt,
    players: '2 players',
    icon: 'discs',
    rules: [
      'Rock beats Scissors, Scissors beats Paper, and Paper beats Rock.',
      'Lock one choice before the deadline. A lone submission wins that round. Two misses or equal choices tie.',
      'Every round counts toward the series limit. The most round wins takes the series.',
    ],
  },
  {
    id: 'word-chain',
    title: 'Word Chain',
    category: 'Word and Puzzle Games',
    tags: ['Competitive Games'],
    players: '2–12 players',
    description: 'Link unused words before the turn timer expires.',
    rules: [
      'Start with the last letter of the previous word. Survival costs one life for a miss. Score Attack rewards length.',
    ],
    artwork: phaseArt0,
    icon: 'quiz',
  },
  {
    id: 'memory-cards',
    title: 'Memory Cards',
    category: 'Memory and Brain Games',
    tags: ['Card Games'],
    players: '2–6 players',
    description: 'Flip two cards and remember where their partners hide.',
    rules: ['Matching cards earn one point and another turn. The highest scores share the win.'],
    artwork: phaseArt1,
    icon: 'tic',
  },
  {
    id: 'typing-race',
    title: 'Typing Race',
    category: 'Competitive Games',
    tags: ['Word and Puzzle Games'],
    players: '2–12 players',
    description: 'Race through original passages with live progress and accuracy.',
    rules: [
      'Type each highlighted character. Retry mistakes. Sprint ends on the first eligible finish. Standard ranks finishers by time. Timed ranks correct characters then accuracy.',
    ],
    artwork: phaseArt2,
    icon: 'discs',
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
