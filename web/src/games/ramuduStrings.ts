export const roles = [
  ['Ramudu', 'రాముడు'],
  ['Sita', 'సీత'],
  ['Lakshmanudu', 'లక్ష్మణుడు'],
  ['Hanumanthudu', 'హనుమంతుడు'],
  ['Bharathudu', 'భరతుడు'],
  ['Sugrivudu', 'సుగ్రీవుడు'],
] as const;

export const notebook = {
  title: ['Ramudu Sita', 'రాముడు సీత'],
  yours: ['Your chit', 'మీ చీటీ'],
  open: ['Open your chit', 'చీటీ తెరవండి'],
  opening: ['Chits are ready', 'చీటీలు సిద్ధంగా ఉన్నాయి'],
  question: ['Who is Sita?', 'సీత ఎవరు?'],
  points: ['Total points', 'మొత్తం పాయింట్లు'],
  round: ['Round', 'రౌండ్'],
  discussion: ['Discuss before the guess', 'ఊహించే ముందు చర్చించండి'],
  correct: ['Ramudu found Sita', 'రాముడు సీతను గుర్తించాడు'],
  incorrect: ['Sita stayed hidden', 'సీతను గుర్తించలేకపోయారు'],
  history: ['Round history', 'గత రౌండ్లు'],
  computer: ['Computer', 'కంప్యూటర్'],
  chooseClaim: ['Choose a claim', 'ఒక పాత్రను ఎంచుకోండి'],
  claim: ['Claims to be', 'అని చెబుతున్నారు'],
  winner: ['Winner', 'విజేత'],
  winners: ['Winners', 'విజేతలు'],
  next: ['Next round', 'తదుపరి రౌండ్'],
} as const;

export function label(pair: readonly [string, string], language: number) {
  return language === 2 ? pair.join(' · ') : pair[language === 1 ? 1 : 0];
}
