import { expect, test, type Page, type TestInfo } from '@playwright/test';

import { readFileSync } from 'node:fs';
const dictionary = readFileSync(
  new URL('../../internal/games/wordchain/english.txt', import.meta.url),
  'utf8',
).split(/\s+/);
const gameTitle = 'Rock Paper Scissors';

async function enter(
  page: Page,
  name: string,
  action: 'Create room' | 'Join room' | 'Open practice room',
) {
  const form = page.getByRole('dialog');
  await form.getByLabel('Guest nickname').fill(name);
  const access = form.getByLabel('Alpha access code');
  if (await access.isVisible()) await access.fill(Buffer.alloc(32).toString('base64'));
  await form.getByRole('button', { name: action, exact: true }).click();
  await expect(page.getByText('Room connected', { exact: true })).toBeVisible();
}

async function computer(host: Page, name: string) {
  await host.getByRole('button', { name: 'Add Computer Player', exact: true }).click();
  const form = host.getByRole('dialog', { name: 'Add Computer Player' });
  await form.getByLabel('Computer name').fill(name);
  await form.getByLabel('Computer difficulty').selectOption('medium');
  await form.getByLabel('Reaction delay (ms)').fill('50');
  await form.getByRole('button', { name: 'Add computer', exact: true }).click();
  await expect(form).toHaveCount(0);
}

async function ready(host: Page, ...players: Page[]) {
  for (const [i, page] of players.entries()) {
    await page.getByRole('button', { name: 'Mark ready', exact: true }).click();
    await expect(host.getByText('Connected · Ready', { exact: true })).toHaveCount(i + 1);
  }
  const start = host.getByRole('button', { name: 'Start match', exact: true });
  await expect(start).toBeEnabled();
  await start.click();
  await expect(host.getByRole('heading', { name: 'Match in progress' })).toBeVisible();
}

async function back(host: Page) {
  await expect(host.getByRole('heading', { name: 'Match results' })).toBeVisible({
    timeout: 10_000,
  });
  await host.getByRole('button', { name: 'Return to lobby' }).click();
  await expect(host.getByLabel('Game selection')).toBeVisible();
}

async function noOverflow(page: Page) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    await page.evaluate(() => window.innerWidth),
  );
}

async function screenshot(page: Page, info: TestInfo, name: string) {
  if (process.env.RYEVO_BROWSER_EVIDENCE !== '1') return;
  await page
    .locator('.match-panel')
    .screenshot({ path: info.outputPath(name), animations: 'disabled' });
}

type Projection = { ready?: boolean[]; reveal?: unknown; ownChoice?: string };

function wire(page: Page) {
  const frames: Projection[] = [];
  page.on('websocket', (socket) => {
    if (!socket.url().includes('/ws/v1/rooms/')) return;
    socket.on('framereceived', ({ payload }) => {
      const frame = JSON.parse(String(payload)) as {
        type?: string;
        room?: { match?: { gameKey: string; projection?: Projection } };
      };
      const match = frame.room?.match;
      if (
        frame.type === 'room.snapshot' &&
        match?.gameKey === 'rock-paper-scissors' &&
        match.projection
      )
        frames.push(match.projection);
    });
  });
  return frames;
}

async function playGrid(
  host: Page,
  players: Page[],
  board: string,
  selector: string,
  actionLimit: number,
) {
  for (let moves = 0; moves <= actionLimit; moves++) {
    const finished = host.getByRole('heading', { name: 'Match results' });
    const actor = async () => {
      if (await finished.isVisible()) return -2;
      for (const [index, player] of players.entries()) {
        if (await player.getByText(/^Your turn/).isVisible()) return index;
      }
      return -1;
    };
    await expect.poll(actor).not.toBe(-1);
    const seat = await actor();
    if (seat === -2) return;
    if (seat < 0) continue;
    const button = players[seat].getByRole('group', { name: board }).locator(selector).first();
    const name = await button.getAttribute('aria-label');
    if (!name) throw new Error('Expected a named grid action');
    await button.click();
    await expect(players[seat].getByRole('button', { name, exact: true })).toHaveCount(0);
    if (moves === actionLimit) throw new Error('Grid match exceeded its move count');
  }
}

test('four seats play both grid games, then two play a private-choice series in the same room', async ({
  browser,
  page: host,
  baseURL,
}, info) => {
  test.setTimeout(120_000);
  await host.setViewportSize({ width: 1280, height: 900 });
  const https = baseURL?.startsWith('https:') ?? false;
  const contexts = await Promise.all(
    ['Ada', 'Lin', 'Sam'].map((_, i) =>
      browser.newContext({
        baseURL,
        ignoreHTTPSErrors: https,
        viewport: { width: i === 0 ? 360 : 1080, height: 820 },
        hasTouch: i === 0,
        colorScheme: i === 0 ? 'light' : 'dark',
        reducedMotion: 'reduce',
      }),
    ),
  );
  try {
    const players = await Promise.all(contexts.map((context) => context.newPage()));
    const [ada, lin, sam] = players;
    const hostFrames = wire(host);
    const adaFrames = wire(ada);
    const linFrames = wire(lin);
    const samFrames = wire(sam);
    await host.goto('/');
    await host.getByLabel('Game category').selectOption('Backbench Classics');
    await expect(host.getByText('From the last bench to the online world.')).toBeVisible();
    await expect(host.getByRole('article')).toHaveCount(5);
    await host.getByRole('button', { name: 'Play Online: SOS', exact: true }).click();
    await enter(host, 'Host', 'Create room');

    const invite = await host.getByLabel('Invitation link').inputValue();
    const room = host.url();
    const code = await host.getByLabel('Room code', { exact: true }).inputValue();
    await host.getByRole('button', { name: 'Switch to spectator', exact: true }).click();
    await expect(host.getByText('Spectate & Host', { exact: true })).toBeVisible();

    const save = host.getByRole('button', { name: 'Save room settings' });
    await host.getByLabel('Player limit').fill('4');
    await host.getByLabel('Board size').selectOption('3');
    await host.getByLabel('Starting player').selectOption('1');
    await save.click();
    for (const [index, player] of players.entries()) {
      await player.goto(invite);
      await enter(player, ['Ada', 'Lin', 'Sam'][index], 'Join room');
    }
    await ada.getByRole('button', { name: 'Light theme', exact: true }).click();
    await expect(ada.locator('html')).toHaveAttribute('data-theme', 'light');
    await computer(host, 'Notebook Bot');

    await ready(host, ...players);
    const sos = host.getByRole('group', { name: 'SOS board' });
    await expect(sos.getByRole('button')).toHaveCount(0);
    const adaBoard = ada.getByRole('group', { name: 'SOS board' });
    const first = adaBoard.getByRole('button', { name: 'row 1, column 1: Empty', exact: true });
    await expect(first).toBeEnabled();
    await first.focus();
    await first.press('ArrowRight');
    await expect(
      adaBoard.getByRole('button', { name: 'row 1, column 2: Empty', exact: true }),
    ).toBeFocused();
    await first.tap();
    await lin
      .getByRole('group', { name: 'Select a letter' })
      .getByRole('button', { name: 'O', exact: true })
      .click();
    await lin.getByRole('button', { name: 'row 1, column 2: Empty', exact: true }).click();
    await sam.getByRole('button', { name: 'row 1, column 3: Empty', exact: true }).click();
    await expect(host.getByText('Scoring lines (1)')).toBeVisible();
    await noOverflow(ada);
    await noOverflow(host);
    await screenshot(ada, info, 'production-backbench-sos-mobile-light.png');
    await playGrid(host, players, 'SOS board', 'button[aria-disabled="false"]', 6);
    await back(host);

    await host.getByLabel('Game selection').selectOption('dots-and-boxes');
    await host.getByLabel('Player limit').fill('4');
    await host.getByLabel('Columns of boxes').fill('2');
    await host.getByLabel('Rows of boxes').fill('2');
    await host.getByLabel('Starting player').selectOption('1');
    await save.click();
    await ready(host, ...players);
    const dots = host.getByRole('group', { name: 'Dots and Boxes board' });
    await expect(dots.getByRole('button')).toHaveCount(0);
    await ada
      .getByRole('button', { name: 'Horizontal edge, row 1, column 1, open', exact: true })
      .tap();
    await expect(dots.locator('.dots-edge[data-owner="1"]')).toHaveCount(1);
    await noOverflow(ada);
    await noOverflow(host);
    await screenshot(host, info, 'production-backbench-dots-spectator-desktop.png');
    await playGrid(host, players, 'Dots and Boxes board', 'button[aria-disabled="false"]', 11);
    await back(host);

    await host.getByRole('button', { name: 'Remove Notebook Bot' }).click();
    await expect(host.getByRole('button', { name: 'Remove Notebook Bot' })).toHaveCount(0);
    await host.getByLabel('Game selection').selectOption('rock-paper-scissors');
    await host.getByRole('checkbox', { name: 'Sam', exact: true }).setChecked(false);
    await host.getByRole('checkbox', { name: 'Ada', exact: true }).setChecked(true);
    await host.getByRole('checkbox', { name: 'Lin', exact: true }).setChecked(true);
    await host.getByLabel('Series length').selectOption('1');
    await host.getByLabel('Reveal duration (milliseconds)').fill('5000');
    await save.click();
    await ready(host, ada, lin);
    await ada.getByRole('button', { name: 'Rock', exact: true }).click();
    await expect(ada.getByText('Rock locked in.', { exact: false })).toBeVisible();
    await expect(lin.getByText('Opponent ready.', { exact: false })).toBeVisible();
    await expect(sam.getByRole('button', { name: 'Rock', exact: true })).toHaveCount(0);
    for (const frames of [hostFrames, linFrames, samFrames]) {
      await expect.poll(() => frames.at(-1)?.ready).toEqual([true, false]);
      expect(frames.at(-1)).not.toHaveProperty('ownChoice');
      expect(frames.at(-1)).not.toHaveProperty('reveal');
    }
    expect(adaFrames.at(-1)).toHaveProperty('ownChoice', 'rock');
    await lin.reload();
    await expect(lin.getByText('Opponent ready.', { exact: false })).toBeVisible();
    expect(linFrames.at(-1)).not.toHaveProperty('ownChoice');
    await noOverflow(ada);
    await noOverflow(host);
    await lin.getByRole('button', { name: 'Paper', exact: true }).click();
    await expect(host.getByText('Lin wins the round')).toBeVisible();
    await screenshot(host, info, 'production-backbench-rps-desktop-reveal.png');
    await back(host);

    await host.getByLabel('Game selection').selectOption('tic-tac-toe');
    await save.click();
    await ready(host, ada, lin);
    await expect(host.getByRole('group', { name: 'Tic-Tac-Toe board' })).toBeVisible();
    await host.getByRole('button', { name: 'End match', exact: true }).click();
    await host.getByRole('button', { name: 'End for everyone' }).click();
    await back(host);
    await expect(host.getByLabel('Invitation link')).toHaveValue(invite);
    await expect(host.getByLabel('Room code', { exact: true })).toHaveValue(code);
    expect(host.url()).toBe(room);
  } finally {
    await Promise.all(contexts.map((context) => context.close()));
  }
});

test('mixed roster completes word, memory and speed games in one persistent room', async ({
  page: host,
  browser,
  baseURL,
}, info) => {
  test.setTimeout(240000);
  const contexts = await Promise.all(
    [360, 1080].map((width) =>
      browser.newContext({
        baseURL,
        ignoreHTTPSErrors: true,
        viewport: { width, height: 820 },
        reducedMotion: 'reduce',
      }),
    ),
  );
  try {
    const humans = await Promise.all(contexts.map((c) => c.newPage()));
    await host.goto('/');
    await host.getByRole('button', { name: 'Play Online: Word Chain', exact: true }).click();
    await enter(host, 'Host', 'Create room');
    const url = host.url(),
      invite = await host.getByLabel('Invitation link').inputValue(),
      code = await host.getByLabel('Room code', { exact: true }).inputValue();
    await host.getByRole('button', { name: 'Switch to spectator', exact: true }).click();
    await host.getByLabel('Player limit').fill('3');
    await host.getByLabel('Rounds (Classic and Score Attack)').fill('1');
    const save = host.getByRole('button', { name: 'Save room settings' });
    await save.click();
    for (const [i, page] of humans.entries()) {
      await page.goto(invite);
      await enter(page, ['Amber', 'Birch'][i], 'Join room');
    }
    await computer(host, 'Fern');
    await ready(host, ...humans);
    await host.reload();
    await expect(
      host.locator('.match-panel').getByRole('region', { name: 'Word Chain', exact: true }),
    ).toBeVisible();
    await screenshot(host, info, 'word-chain-spectator.png');
    const used = new Set<string>();
    for (const player of humans) {
      const field = player.getByLabel('Next word');
      await expect(field).toBeVisible();
      const letter = (await player.locator('.prompt strong').innerText()).toLowerCase();
      const word = dictionary.find((w) => w.length >= 3 && w.startsWith(letter) && !used.has(w));
      if (!word) throw Error('missing fixture word');
      used.add(word);
      await field.fill(word);
      await field.press('Enter');
    }
    await back(host);
    await host.getByLabel('Game selection').selectOption('memory-cards');
    await host.getByLabel('Mismatch reveal (milliseconds)').fill('500');
    await save.click();
    await ready(host, ...humans);
    const cards = host.locator('.cards');
    await expect(cards.getByRole('button')).toHaveCount(16);
    await humans[0].getByRole('button', { name: 'Card 1, face down', exact: true }).click();
    await expect(cards.getByRole('button', { name: 'Card 1, face down', exact: true })).toHaveCount(
      0,
    );
    await humans[0].reload();
    await expect(
      humans[0].getByRole('button', { name: 'Card 1, face down', exact: true }),
    ).toHaveCount(0);
    await noOverflow(humans[0]);
    await screenshot(humans[0], info, 'memory-mobile.png');
    const observations = new Map<number, string>();
    for (let step = 0; step < 200; step++) {
      if (await host.getByRole('heading', { name: 'Match results' }).isVisible()) break;
      const labels = await cards
        .getByRole('button')
        .evaluateAll((nodes) => nodes.map((n) => n.getAttribute('aria-label') ?? ''));
      const open: number[] = [];
      const down: number[] = [];
      labels.forEach((label, i) => {
        const name = label.split(', ')[1];
        if (name === 'face down') down.push(i);
        else if (name) {
          observations.set(i, name);
          if (!label.includes('claimed by')) open.push(i);
        }
      });
      for (const page of humans) {
        const choices = page.locator('.cards button[aria-disabled="false"]');
        if (!(await choices.count())) continue;
        const target = open.length
          ? down.find((i) => observations.get(i) === observations.get(open[0]))
          : down.find(
              (i) =>
                observations.has(i) &&
                down.some((j) => i !== j && observations.get(i) === observations.get(j)),
            );
        const pick = target ?? down.find((i) => !observations.has(i)) ?? down[0];
        if (pick === undefined) continue;
        const button = page.getByRole('button', {
          name: 'Card ' + (pick + 1) + ', face down',
          exact: true,
        });
        if (await button.isEnabled()) {
          await button.click();
          await expect(button).toHaveCount(0);
        }
        break;
      }
      if (open.length === 2)
        await expect
          .poll(async () => cards.locator('[data-up="true"]:not(:has(b))').count())
          .not.toBe(2);
    }
    await back(host);
    await host.getByLabel('Game selection').selectOption('typing-race');
    await host.getByLabel('Race format').selectOption('2');
    await host.getByLabel('Time limit (seconds)').fill('15');
    await save.click();
    await ready(host, ...humans);
    const input = humans[0].getByRole('textbox', { name: 'Race input' });
    await expect(input).toBeVisible();
    const text = await humans[0].locator('.passage').innerText();
    await input.pressSequentially(text.slice(0, 6), { delay: 100 });
    await expect(humans[0].locator('.passage span')).toHaveText(text.slice(0, 6));
    await expect(host.getByRole('progressbar', { name: 'Amber progress' })).toHaveAttribute(
      'aria-valuenow',
      '6',
    );
    await humans[0].reload();
    await expect(humans[0].locator('.passage span')).toHaveText(text.slice(0, 6));
    await screenshot(host, info, 'typing-race-tracks.png');
    await expect(host.getByRole('heading', { name: 'Match results' })).toBeVisible({
      timeout: 20000,
    });
    await back(host);
    for (const key of ['sos', 'trivia']) {
      await host.getByLabel('Game selection').selectOption(key);
      await save.click();
      await ready(host, ...humans);
      await host.getByRole('button', { name: 'End match', exact: true }).click();
      await host.getByRole('button', { name: 'End for everyone' }).click();
      await back(host);
    }
    await expect(host.getByLabel('Room code', { exact: true })).toHaveValue(code);
    await expect(host.getByLabel('Invitation link')).toHaveValue(invite);
    expect(host.url()).toBe(url);
  } finally {
    await Promise.all(contexts.map((c) => c.close()));
  }
});

test('strategic and childhood games share a room and preserve private chits @development', async ({
  page: host,
  browser,
  baseURL,
}, info) => {
  test.setTimeout(200000);
  const contexts = await Promise.all(
    [380, 1040].map((width) =>
      browser.newContext({ baseURL, ignoreHTTPSErrors: true, viewport: { width, height: 820 } }),
    ),
  );
  try {
    const humans = await Promise.all(contexts.map((context) => context.newPage()));
    await host.goto('/');
    await host.getByRole('button', { name: 'Play Online: Chess', exact: true }).click();
    await enter(host, 'Host', 'Create room');
    const invite = await host.getByLabel('Invitation link').inputValue(),
      url = host.url();
    await host.getByRole('button', { name: 'Switch to spectator', exact: true }).click();
    await expect(host.getByText('Spectate & Host', { exact: true })).toBeVisible();
    const save = host.getByRole('button', { name: 'Save room settings' });
    await host.getByLabel('First seat color').selectOption('1');
    await host.getByLabel('Time control').selectOption('8');
    await save.click();
    for (const [i, page] of humans.entries()) {
      await page.goto(invite);
      await enter(page, ['Anu', 'Kiran'][i], 'Join room');
    }
    await ready(host, ...humans);
    const board = (page: Page) => page.getByRole('group', { name: 'Chessboard' });
    await humans[0].getByRole('button', { name: 'Offer draw', exact: true }).click();
    await humans[1].getByRole('button', { name: 'Decline draw', exact: true }).click();
    await expect(humans[0].getByRole('button', { name: 'Offer draw', exact: true })).toBeVisible();
    for (const [i, [from, to, piece]] of [
      ['f2', 'f3', 'pawn'],
      ['e7', 'e5', 'pawn'],
      ['g2', 'g4', 'pawn'],
      ['d8', 'h4', 'queen'],
    ].entries()) {
      const page = humans[i % 2];
      await board(page)
        .getByRole('button', { name: new RegExp('^' + from + ',') })
        .click();
      await board(page)
        .getByRole('button', { name: new RegExp('^' + to + ',') })
        .click();
      if (i === 1) {
        await humans[0].reload();
        await expect(
          board(humans[0]).getByRole('button', { name: 'e5, black pawn', exact: true }),
        ).toBeVisible();
      }
      if (i < 3)
        await expect(
          board(host).getByRole('button', {
            name: to + ', ' + (i % 2 ? 'black ' : 'white ') + piece,
            exact: true,
          }),
        ).toBeVisible();
    }
    await expect(host.getByRole('link', { name: 'Export final PGN' })).toBeVisible();
    await back(host);
    await host.getByLabel('Game selection').selectOption('ludo');
    await host.getByLabel('Player limit').fill('4');
    await save.click();
    await computer(host, 'Lotus');
    await computer(host, 'Mango');
    await ready(host, ...humans);
    const ludo = humans[0]
      .locator('.match-panel')
      .getByRole('region', { name: 'Ludo', exact: true });
    await expect(ludo.getByRole('button', { name: 'Roll dice' })).toBeEnabled();
    await ludo.getByRole('button', { name: 'Roll dice' }).click();
    await screenshot(humans[0], info, 'production-ludo-mobile.png');
    async function cancel() {
      await host.getByRole('button', { name: 'End match', exact: true }).click();
      await host.getByRole('button', { name: 'End for everyone' }).click();
      await back(host);
    }
    await cancel();
    await host.getByLabel('Game selection').selectOption('draw-and-guess');
    await save.click();
    await ready(host, ...humans);
    const panel = (page: Page) =>
      page.locator('.match-panel').getByRole('region', { name: 'Draw and Guess', exact: true });
    const word = await panel(humans[0]).locator('[role=status] strong').innerText();
    expect(word).toMatch(/^[a-z]+$/);
    const canvas = panel(humans[0]).locator('canvas');
    await canvas.scrollIntoViewIfNeeded();
    const rect = await canvas.boundingBox();
    if (!rect) throw Error('canvas unavailable');
    await humans[0].mouse.move(rect.x + rect.width * 0.25, rect.y + rect.height * 0.5);
    await humans[0].mouse.down();
    await humans[0].mouse.move(rect.x + rect.width * 0.75, rect.y + rect.height * 0.5, {
      steps: 10,
    });
    await humans[0].mouse.up();
    const pixel = () =>
      panel(humans[1])
        .locator('canvas')
        .evaluate(
          (el) => (el as HTMLCanvasElement).getContext('2d')?.getImageData(300, 300, 1, 1).data[0],
        );
    await expect.poll(pixel).toBe(38);
    await humans[1].reload();
    await expect.poll(pixel).toBe(38);
    await panel(humans[1]).getByLabel('Your guess').fill(word);
    await panel(humans[1]).getByRole('button', { name: 'Guess', exact: true }).click();
    await expect(panel(host).getByText('The word was')).toBeVisible();
    await screenshot(host, info, 'production-draw-reveal.png');
    await cancel();
    await host.getByLabel('Game selection').selectOption('ramudu-sita');
    await host.getByLabel('Player limit').fill('6');
    await host.getByLabel('Notebook language').selectOption('2');
    await host.getByLabel('Guess time (seconds)').fill('5');
    await host.getByLabel('Reveal time (milliseconds)').fill('2500');
    await save.click();
    await computer(host, 'Neem');
    await ready(host, ...humans);
    const notebook = (page: Page) => page.locator('.match-panel .notebook');
    await notebook(humans[1])
      .getByRole('button', { name: /Open your chit/ })
      .click();
    await expect(notebook(humans[1]).locator('.opened')).toBeVisible();
    await expect(notebook(host).locator('.opened')).toHaveCount(0);
    await humans[1].reload();
    await expect(notebook(humans[1]).locator('.opened')).toBeVisible();
    await expect(notebook(host).locator('details')).toBeVisible({ timeout: 20000 });
    await expect(
      notebook(host).locator('li small').filter({ hasText: 'భరతుడు' }).first(),
    ).toBeVisible();
    await expect(notebook(host).getByText('సుగ్రీవుడు', { exact: false })).toHaveCount(0);
    await screenshot(notebook(host).page(), info, 'production-ramudu-five.png');
    await host.getByRole('button', { name: 'Return to lobby' }).waitFor({ timeout: 70000 });
    await back(host);
    await computer(host, 'Jasmine');
    await ready(host, ...humans);
    await expect(
      notebook(host).locator('li small').filter({ hasText: 'సుగ్రీవుడు' }).first(),
    ).toBeVisible({ timeout: 20000 });
    await screenshot(host, info, 'production-ramudu-six.png');
    await cancel();
    await expect(host.getByLabel('Invitation link')).toHaveValue(invite);
    expect(host.url()).toBe(url);
  } finally {
    await Promise.all(contexts.map((context) => context.close()));
  }
});

for (const title of ['Chess', 'Ludo', 'Draw and Guess', 'Ramudu Sita']) {
  test(
    'computer practice starts ' + title + (title === 'Ramudu Sita' ? '' : ' @development'),
    async ({ page }) => {
      await page.setViewportSize({ width: 390, height: 800 });
      await page.goto('/');
      await page.getByRole('button', { name: 'Play vs Computer: ' + title, exact: true }).click();
      await enter(page, 'Practice Guest', 'Open practice room');
      await page.getByRole('button', { name: 'Start practice' }).click();
      const panel = page.locator('.match-panel').getByRole('region', { name: title, exact: true });
      await expect(panel).toBeVisible();
      await noOverflow(page);
      if (title === 'Draw and Guess') {
        await expect(panel.getByRole('textbox', { name: 'Your guess' })).toBeVisible();
        await expect
          .poll(() =>
            panel
              .locator('canvas')
              .evaluate(
                (el) =>
                  (el as HTMLCanvasElement).getContext('2d')?.getImageData(300, 300, 1, 1).data[0],
              ),
          )
          .toBeGreaterThan(0);
      }
    },
  );
}
for (const game of ['Word Chain', 'Memory Cards', 'Typing Race']) {
  test('mobile practice accepts input and restores ' + game, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    await page.goto('/');
    await page.getByRole('button', { name: 'Play vs Computer: ' + game, exact: true }).click();
    await enter(page, 'Practice Guest', 'Open practice room');
    if (game === 'Word Chain') {
      await page.getByLabel('Starting letter').fill('1');
      await page.getByRole('button', { name: 'Save practice settings' }).click();
    }
    await page.getByRole('button', { name: 'Start practice' }).click();
    const panel = page.locator('.match-panel').getByRole('region', { name: game, exact: true });
    await expect(panel).toBeVisible();
    if (game === 'Word Chain') {
      await panel.getByLabel('Next word').fill('apple');
      await panel.getByRole('button', { name: 'Play word' }).click();
      await expect(panel.getByLabel('Recent words')).toContainText('apple');
    } else if (game === 'Memory Cards') {
      await panel.getByRole('button', { name: 'Card 1, face down', exact: true }).click();
      await expect(
        panel.getByRole('button', { name: 'Card 1, face down', exact: true }),
      ).toHaveCount(0);
    } else {
      const input = panel.getByLabel('Race input');
      const passage = await panel.locator('.passage').innerText();
      await input.pressSequentially(passage.slice(0, 12), { delay: 140 });
      await expect(
        panel.getByRole('progressbar', { name: 'Practice Guest progress' }),
      ).toHaveAttribute('aria-valuenow', '12');
    }
    await page.reload();
    await expect(panel).toBeVisible();
    await noOverflow(page);
    await page.getByRole('button', { name: 'End match', exact: true }).click();
    await page.getByRole('button', { name: 'End for everyone' }).click();
    await page.getByRole('button', { name: 'Rematch', exact: true }).click();
    await expect(panel).toBeVisible();
  });
}
for (const game of ['SOS', 'Dots and Boxes', gameTitle]) {
  test(`mobile private practice starts ${game}, accepts play, and rematches`, async ({
    browser,
    baseURL,
  }) => {
    const context = await browser.newContext({
      baseURL,
      ignoreHTTPSErrors: baseURL?.startsWith('https:'),
      viewport: { width: 320, height: 780 },
      hasTouch: true,
      reducedMotion: 'reduce',
    });
    try {
      const page = await context.newPage();
      await page.goto('/');
      await page.getByRole('button', { name: `Play vs Computer: ${game}`, exact: true }).click();
      await enter(page, 'Practice Guest', 'Open practice room');
      if (game === 'SOS') await page.getByLabel('Board size').selectOption('10');
      if (game === 'Dots and Boxes') {
        await page.getByLabel('Columns of boxes').fill('7');
        await page.getByLabel('Rows of boxes').fill('7');
      }
      if (game !== gameTitle) await page.getByLabel('Starting player').selectOption('1');
      await page.getByRole('button', { name: 'Save practice settings' }).click();
      await page.getByRole('button', { name: 'Start practice' }).click();
      const panel = page.getByRole('region', { name: game, exact: true });
      await expect(panel).toBeVisible();
      if (game === gameTitle) {
        await panel.getByRole('button', { name: 'Scissors', exact: true }).tap();
        await expect(panel.getByText(/wins the round|Tied round/)).toBeVisible();
      } else {
        await panel.locator('button[aria-disabled="false"]').first().tap();
        await expect(panel.getByText(/^Your turn/)).toBeVisible();
        await expect(panel.locator('[data-last="true"]')).toHaveCount(1);
      }
      await noOverflow(page);
      await page.getByRole('button', { name: 'End match', exact: true }).click();
      await page.getByRole('button', { name: 'End for everyone' }).click();
      await page.getByRole('button', { name: 'Rematch', exact: true }).click();
      await expect(panel).toBeVisible();
    } finally {
      await context.close();
    }
  });
}

test('a host watches two computers finish Rock Paper Scissors', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: `Play Online: ${gameTitle}`, exact: true }).click();
  await page.getByRole('dialog').getByLabel('Participation').selectOption('spectator');
  await enter(page, 'Watch Host', 'Create room');
  await computer(page, 'Atlas');
  await computer(page, 'Orbit');
  await ready(page);
  await expect(page.getByRole('button', { name: 'Rock', exact: true })).toHaveCount(0);
  await expect(page.getByRole('heading', { name: 'Match results' })).toBeVisible({
    timeout: 15_000,
  });
  await expect(page.getByRole('button', { name: 'Rematch', exact: true })).toBeEnabled();
});
