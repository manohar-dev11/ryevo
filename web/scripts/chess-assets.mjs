import { createHash } from 'node:crypto';
import { mkdir, readFile, writeFile } from 'node:fs/promises';

const root = new URL('../.chess-assets/', import.meta.url);
const engine = 'https://github.com/nmrugg/stockfish.js/releases/download/v19.0.2/';
const openings =
  'https://raw.githubusercontent.com/lichess-org/chess-openings/48a8c0e733facfdc9a3723fe882e51ec28014074/';
const assets = {
  'stockfish-19-lite-single.js': [
    engine,
    '2ecba87750dc4dbd47085c1975610980f0cedba87ebab2e47a91f43ba5c3404c',
  ],
  'stockfish-19-lite-single.wasm': [
    engine,
    'ee4f115bdb2d32cadf96cada104a05b5ec257d7ad6f57582190b49bc71f096de',
  ],
};
const digest = (bytes) => createHash('sha256').update(bytes).digest('hex');
async function fetchBytes(url) {
  const response = await fetch(url, { signal: AbortSignal.timeout(60_000) });
  if (!response.ok) throw new Error(`Asset download failed (${response.status})`);
  return Buffer.from(await response.arrayBuffer());
}
await mkdir(root, { recursive: true });
await Promise.all(
  Object.entries(assets).map(async ([name, [base, sha]]) => {
    const target = new URL(name, root);
    let bytes = await readFile(target).catch(() => null);
    if (!bytes || digest(bytes) !== sha) bytes = await fetchBytes(base + name);
    if (digest(bytes) !== sha) throw new Error(`SHA-256 mismatch for ${name}`);
    await writeFile(target, bytes);
    process.stdout.write(`${name}: ${bytes.length} bytes (verified)\n`);
  }),
);
const tables = await Promise.all(
  [...'abcde'].map(async (letter) => (await fetchBytes(openings + letter + '.tsv')).toString()),
);
await writeFile(
  new URL('openings.tsv', root),
  tables
    .map((table, index) =>
      index === 0 ? table.trim() : table.trim().split('\n').slice(1).join('\n'),
    )
    .join('\n'),
);
