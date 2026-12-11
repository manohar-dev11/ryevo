import { expect, test, type Page } from '@playwright/test';

const released = [
  ['tic-tac-toe', 'Tic-Tac-Toe'],
  ['connect-four', 'Four in a Row'],
  ['trivia', 'Multiplayer Trivia'],
  ['sos', 'SOS'],
  ['dots-and-boxes', 'Dots and Boxes'],
  ['rock-paper-scissors', 'Rock Paper Scissors'],
  ['word-chain', 'Word Chain'],
  ['memory-cards', 'Memory Cards'],
  ['typing-race', 'Typing Race'],
  ['ramudu-sita', 'Ramudu Sita'],
];
const upcoming = [
  ['chess', 'Chess'],
  ['ludo', 'Ludo'],
  ['draw-and-guess', 'Draw and Guess'],
];
async function enter(page: Page, name: string, action: string) {
  const form = page.getByRole('dialog');
  await form.getByLabel('Guest nickname').fill(name);
  const code = form.getByLabel('Alpha access code');
  if (await code.isVisible()) await code.fill(Buffer.alloc(32).toString('base64'));
  await form.getByRole('button', { name: action, exact: true }).click();
  await expect(page.getByText('Room connected', { exact: true })).toBeVisible();
}
test('ten released games share one room and unreleased games are blocked @release', async ({
  page: host,
  browser,
  baseURL,
}, info) => {
  test.setTimeout(220_000);
  const context = await browser.newContext({
    baseURL,
    ignoreHTTPSErrors: true,
    viewport: { width: 390, height: 840 },
  });
  const guest = await context.newPage();
  try {
    await host.goto('/');
    await expect(host.getByText('Alpha 2 · Build 0.2.0-alpha.2')).toBeVisible();
    const catalog = (await (await host.request.get('/api/v1/games')).json()) as {
      key: string;
      playable: boolean;
      availability: string;
      computerDifficulties?: string[];
    }[];
    expect(
      catalog
        .filter((x) => x.playable)
        .map((x) => x.key)
        .sort(),
    ).toEqual(released.map(([key]) => key).sort());
    expect(
      catalog
        .filter((x) => x.availability === 'coming_soon')
        .map((x) => x.key)
        .sort(),
    ).toEqual(upcoming.map(([key]) => key).sort());
    for (const [key, title] of upcoming) {
      const card = host
        .getByRole('article')
        .filter({ has: host.getByRole('heading', { name: title, exact: true }) });
      await expect(card.getByText('Coming Soon', { exact: true })).toBeVisible();
      await expect(card.getByRole('button')).toHaveCount(0);
      expect(catalog.find((x) => x.key === key)?.computerDifficulties).toBeUndefined();
    }
    await host.goto('/rooms/chess?game=chess');
    await expect(host.getByRole('heading', { name: 'Discover games' })).toBeVisible();
    await expect(host.getByRole('dialog')).toHaveCount(0);
    await host.getByRole('button', { name: 'Play Online: Tic-Tac-Toe', exact: true }).click();
    await enter(host, 'Host', 'Create room');
    const url = host.url(),
      invite = await host.getByLabel('Invitation link').inputValue();
    const code = await host.getByLabel('Room code', { exact: true }).inputValue();
    await guest.goto(invite);
    await enter(guest, 'Guest', 'Join room');
    for (const [key, title] of upcoming) {
      await expect(
        host.getByLabel('Game selection').getByRole('option', { name: title, exact: true }),
      ).toHaveCount(0);
      for (const practice of [false, true]) {
        const response = await guest.request.post('/api/v1/rooms', {
          headers: { origin: new URL(url).origin, 'Idempotency-Key': key + '-' + practice },
          data: {
            gameKey: key,
            hostMode: 'play',
            ...(practice ? { practice: { difficulty: 'easy' } } : {}),
          },
        });
        expect(response.status()).toBe(400);
        expect(await response.json()).toMatchObject({ error: { code: 'GAME_UNAVAILABLE' } });
      }
    }
    const failed = await host.evaluate(
      async (keys) =>
        new Promise<string[]>((resolve, reject) => {
          const socket = new WebSocket(
            location.origin.replace(/^http/, 'ws') + '/ws/v1' + location.pathname,
            'ryevo.v1.json',
          );
          const actions = keys.flatMap((gameKey) => [
            { type: 'room.select_game', payload: { gameKey } },
            { type: 'room.set_settings', payload: { gameKey, playerLimit: 3, spectatorLimit: 4 } },
          ]);
          const codes: string[] = [];
          const timeout = setTimeout(() => {
            socket.close();
            reject(Error('socket rejection timed out'));
          }, 6000);
          let guard: { streamId: string; revision: number } | undefined;
          function send() {
            if (!guard) return;
            socket.send(
              JSON.stringify({
                v: 1,
                requestId: 'gate-' + codes.length,
                ...guard,
                ...actions[codes.length],
              }),
            );
          }
          socket.onmessage = (event) => {
            const frame = JSON.parse(String(event.data)) as {
              type: string;
              streamId: string;
              revision: number;
              error?: { code: string };
            };
            if (frame.type === 'room.snapshot' && !guard) {
              guard = { streamId: frame.streamId, revision: frame.revision };
              send();
            }
            if (frame.type === 'error' || frame.type === 'command.accepted') {
              codes.push(frame.error?.code ?? 'accepted');
              if (codes.length === actions.length) {
                clearTimeout(timeout);
                socket.close();
                resolve(codes);
              } else {
                send();
              }
            }
          };
        }),
      upcoming.map(([key]) => key),
    );
    expect(failed).toEqual(Array(6).fill('GAME_UNAVAILABLE'));
    await host.reload();
    await expect(host.getByText('Room connected', { exact: true })).toBeVisible();

    async function start() {
      for (const page of [guest, host]) {
        const btn = page.getByRole('button', { name: 'Mark ready', exact: true });
        if (await btn.isVisible()) await btn.click();
      }
      const start = host.getByRole('button', { name: 'Start match', exact: true });
      await expect(start).toBeEnabled();
      await start.click();
      await expect(host.getByRole('heading', { name: 'Match in progress' })).toBeVisible();
    }
    async function back(cancel: boolean) {
      if (cancel) {
        await host.getByRole('button', { name: 'End match', exact: true }).click();
        await host.getByRole('button', { name: 'End for everyone', exact: true }).click();
      }
      await host.getByRole('button', { name: 'Return to lobby', exact: true }).click();
      await expect(host.getByLabel('Game selection')).toBeVisible();
    }
    for (const [key] of released.slice(0, 9)) {
      const select = host.getByLabel('Game selection');
      if ((await select.inputValue()) !== key) {
        await select.selectOption(key);
        await host.getByRole('button', { name: 'Save room settings' }).click();
      }
      await start();
      await back(true);
    }
    await host.getByLabel('Game selection').selectOption('ramudu-sita');
    await host.getByLabel('Player limit').fill('5');
    await host.getByLabel('Notebook language').selectOption('2');
    await host.getByLabel('Guess time (seconds)').fill('5');
    await host.getByLabel('Reveal time (milliseconds)').fill('1800');
    await host.getByRole('button', { name: 'Save room settings' }).click();
    for (const name of ['Lotus', 'Mango', 'Neem']) {
      await host.getByRole('button', { name: 'Add Computer Player', exact: true }).click();
      const form = host.getByRole('dialog', { name: 'Add Computer Player' });
      await form.getByLabel('Computer name').fill(name);
      await form.getByLabel('Reaction delay (ms)').fill('50');
      await form.getByRole('button', { name: 'Add computer', exact: true }).click();
      await expect(form).toHaveCount(0);
    }
    await start();
    const notebook = guest.locator('.notebook');
    await notebook.getByRole('button', { name: /Open your chit/ }).click();
    await expect(notebook.locator('.opened')).toBeVisible();
    await guest.reload();
    await expect(notebook.locator('.opened')).toBeVisible();
    await expect(host.locator('.notebook details')).toBeVisible({ timeout: 15_000 });
    if (process.env.RYEVO_BROWSER_EVIDENCE === '1')
      await guest.locator('.match-panel').screenshot({
        path: info.outputPath('production-alpha2-ramudu.png'),
        animations: 'disabled',
      });
    await expect(host.getByRole('heading', { name: 'Match results' })).toBeVisible({
      timeout: 65_000,
    });
    await back(false);
    await expect(host.getByLabel('Room code', { exact: true })).toHaveValue(code);
    await expect(host.getByLabel('Invitation link')).toHaveValue(invite);
    expect(host.url()).toBe(url);
  } finally {
    await context.close();
  }
});
