import { maxGamePlayers, record, standing, type Standing } from '../lib/match';

export function parseTrivia(p: Record<string, unknown>) {
  if (p.stage !== 'answering' && p.stage !== 'reveal' && p.stage !== 'intermission') return;
  if (
    !count(p.number, 1, 20) ||
    !count(p.total, p.number, 20) ||
    !count(p.eligible, 0, maxGamePlayers) ||
    !count(p.submitted, 0, p.eligible) ||
    !Array.isArray(p.standings) ||
    p.standings.length > maxGamePlayers ||
    !p.standings.every(standing) ||
    (p.ownChoice !== undefined && !count(p.ownChoice, 0, 3))
  )
    return;

  const common = {
    number: p.number,
    total: p.total,
    eligible: p.eligible,
    submitted: p.submitted,
    standings: p.standings as Standing[],
    ownChoice: p.ownChoice,
  };
  if (p.stage === 'intermission') {
    if (
      p.prompt !== undefined ||
      p.choices !== undefined ||
      p.reveal !== undefined ||
      p.ownChoice !== undefined
    )
      return;
    return { ...common, stage: 'intermission' as const };
  }
  if (
    typeof p.prompt !== 'string' ||
    typeof p.category !== 'string' ||
    !Array.isArray(p.choices) ||
    p.choices.length !== 4 ||
    !p.choices.every((item): item is string => typeof item === 'string')
  )
    return;
  const question = { ...common, prompt: p.prompt, category: p.category, choices: p.choices };
  if (p.stage === 'answering') {
    if (p.reveal !== undefined) return;
    return { ...question, stage: 'answering' as const };
  }
  const reveal = record(p.reveal);
  const earned = record(reveal?.earned);
  if (
    !reveal ||
    !count(reveal.correct, 0, 3) ||
    typeof reveal.explanation !== 'string' ||
    !earned ||
    !Object.values(earned).every((value) => count(value, 0, 150))
  )
    return;
  const source =
    typeof reveal.source === 'string' && reveal.source.startsWith('https://')
      ? reveal.source
      : undefined;
  return {
    ...question,
    stage: 'reveal' as const,
    correct: reveal.correct,
    explanation: reveal.explanation,
    source,
    earned: earned as Record<string, number>,
  };
}

function count(value: unknown, min: number, max: number): value is number {
  return typeof value === 'number' && Number.isInteger(value) && min <= value && value <= max;
}
