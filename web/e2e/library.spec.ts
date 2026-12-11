import { expect, test, type BrowserContext, type Locator, type Page } from '@playwright/test';

const fixtureAlphaCode = Buffer.alloc(32).toString('base64');

interface WireState {
  streamId: string;
  revision: number;
  room: {
    match?: { id: string; windowId: number; gameKey: string; projection?: Record<string, unknown> };
  };
}

interface RoomTestWindow extends Window {
  roomTestSocket?: WebSocket;
  roomTestState?: WireState;
  triviaWire?: { opened: number; reveals: number; leaked: boolean; privateLocks: number };
}

async function observe(context: BrowserContext) {
  await context.addInitScript(() => {
    const testWindow = window as RoomTestWindow;
    testWindow.triviaWire = { opened: 0, reveals: 0, leaked: false, privateLocks: 0 };
    const Native = window.WebSocket;
    window.WebSocket = class extends Native {
      constructor(url: string | URL, protocols?: string | string[]) {
        super(url, protocols);
        if (!String(url).includes('/ws/v1/rooms/')) return;
        testWindow.roomTestSocket = this;
        this.addEventListener('message', (event) => {
          const frame = JSON.parse(String(event.data));
          if (frame.type !== 'room.snapshot') return;
          testWindow.roomTestState = frame;
          const match = (frame as WireState).room.match;
          const view = match?.projection;
          const audit = testWindow.triviaWire;
          if (!audit || match?.gameKey !== 'trivia' || !view) return;
          const leakedKey = [
            'correct',
            'explanation',
            'source',
            'questions',
            'answerIndex',
            'answers',
          ].some((key) => Object.hasOwn(view, key));
          if (leakedKey) audit.leaked = true;
          if (view.stage === 'answering') {
            audit.opened++;
            if (Object.hasOwn(view, 'reveal')) audit.leaked = true;
          } else if (view.stage === 'reveal' && view.reveal) {
            audit.reveals++;
          }
          if (Object.hasOwn(view, 'ownChoice')) audit.privateLocks++;
        });
      }
    };
  });
}

async function deny(page: Page, type: string, code: string) {
  const result = await page.evaluate((command) => {
    const w = window as RoomTestWindow;
    const socket = w.roomTestSocket;
    const snapshot = w.roomTestState;
    if (!socket || !snapshot || socket.readyState !== WebSocket.OPEN)
      throw new Error('Expected an open room socket');
    const match = snapshot.room.match;
    const payload =
      command === 'game.act' && match
        ? { matchId: match.id, windowId: match.windowId, actionSequence: 1, action: { choice: 0 } }
        : {};
    const requestId = crypto.randomUUID();
    return new Promise<string>((resolve, reject) => {
      const timeout = window.setTimeout(() => {
        socket.removeEventListener('message', receive);
        reject(new Error('Expected command denial'));
      }, 4000);
      function receive(event: MessageEvent) {
        const frame = JSON.parse(String(event.data));
        if (frame.requestId !== requestId) return;
        window.clearTimeout(timeout);
        socket?.removeEventListener('message', receive);
        resolve(frame.error?.code ?? frame.type);
      }
      socket.addEventListener('message', receive);
      socket.send(
        JSON.stringify({
          v: 1,
          type: command,
          requestId,
          streamId: snapshot.streamId,
          revision: snapshot.revision,
          payload,
        }),
      );
    });
  }, type);
  expect(result).toBe(code);
}

async function ready(host: Page, pages: Page[]) {
  for (const [i, player] of pages.entries()) {
    await player.getByRole('button', { name: 'Mark ready', exact: true }).click();
    await expect(host.getByText('Connected · Ready', { exact: true })).toHaveCount(i + 1);
  }
  await host.getByRole('button', { name: 'Start match', exact: true }).click();
  await expect(host.getByRole('heading', { name: 'Match in progress' })).toBeVisible();
}

async function boardMoves(players: [Page, Page], labels: string[], input?: 'keyboard' | 'touch') {
  await expect
    .poll(async () => {
      const first = await players[0].getByText('Your turn', { exact: true }).isVisible();
      const second = await players[1].getByText('Your turn', { exact: true }).isVisible();
      return first || second;
    })
    .toBe(true);
  const first = (await players[0].getByText('Your turn', { exact: true }).isVisible()) ? 0 : 1;
  for (const [index, name] of labels.entries()) {
    const player = players[(first + index) % 2];
    const button = player.getByRole('button', { name, exact: true });
    await expect(button).toBeEnabled();
    if (input === 'keyboard' && index === 0) {
      await button.focus();
      await player.keyboard.press('Enter');
    } else if (input === 'touch') {
      await button.tap();
    } else {
      await button.click();
    }
  }
}

async function enroll(dialog: Locator, name: string, https: boolean) {
  await dialog.getByLabel('Guest nickname').fill(name);
  if (https) await dialog.getByLabel('Alpha access code').fill(fixtureAlphaCode);
}

test('six guests play the production library with a spectating host in one room', async ({
  browser,
  baseURL,
}, info) => {
  test.setTimeout(150_000);
  const https = baseURL?.startsWith('https:') ?? false;
  const evidence = process.env.RYEVO_BROWSER_EVIDENCE === '1';
  const hostContext = await browser.newContext({
    baseURL,
    ignoreHTTPSErrors: https,
    viewport: { width: 1280, height: 850 },
  });
  const contexts = await Promise.all(
    Array.from({ length: 6 }, (_, i) =>
      browser.newContext({
        baseURL,
        ignoreHTTPSErrors: https,
        hasTouch: [0, 2, 3].includes(i),
        viewport: i === 0 ? { width: 320, height: 740 } : { width: 1080, height: 800 },
      }),
    ),
  );
  try {
    await Promise.all([hostContext, ...contexts].map(observe));
    const host = await hostContext.newPage();
    const cdp = evidence ? await hostContext.newCDPSession(host) : undefined;
    const heap: number[] = [];
    let catalogRequests = 0;
    if (evidence)
      host.on('request', (request) => {
        if (new URL(request.url()).pathname === '/api/v1/games') catalogRequests++;
      });
    async function sampleHeap() {
      if (!cdp) return;
      await cdp.send('HeapProfiler.collectGarbage');
      heap.push((await cdp.send('Runtime.getHeapUsage')).usedSize);
    }
    const pageResponse = await host.goto('/');
    if (https) {
      expect(pageResponse?.headers()['strict-transport-security']).toBe('max-age=31536000');
      expect(await (await host.request.get('/health')).json()).toEqual({ status: 'ok' });
      expect(await (await host.request.get('/ready')).json()).toEqual({ status: 'ready' });
    }
    if (evidence) {
      await expect(
        host.getByRole('button', { name: 'Play Online: Tic-Tac-Toe', exact: true }),
      ).toBeEnabled();
      await host.screenshot({
        path: info.outputPath('polish-dashboard.png'),
        animations: 'disabled',
      });
    }
    await host.getByRole('button', { name: 'Play Online: Tic-Tac-Toe', exact: true }).click();
    const create = host.getByRole('dialog');
    await expect(create.getByRole('combobox', { name: 'Game', exact: true })).toHaveValue(
      'tic-tac-toe',
    );
    await enroll(create, 'Rory', https);
    await create.getByLabel('Participation').selectOption('spectator');
    const submit = create.getByRole('button', { name: 'Create room', exact: true });
    if (https) {
      await create.getByLabel('Alpha access code').fill('incorrect fixture');
      await submit.click();
      await expect(create.getByRole('alert')).toHaveText('Enter the private alpha access code.');
      expect(
        (await hostContext.cookies()).some((cookie) => cookie.name.endsWith('ryevo_session')),
      ).toBe(false);
      await create.getByLabel('Alpha access code').fill(fixtureAlphaCode);
    }
    await submit.click();
    await expect(host.getByText('Room connected', { exact: true })).toBeVisible();
    const invite = await host.getByLabel('Invitation link', { exact: true }).inputValue();
    if (https) {
      expect(invite.startsWith(`${baseURL}/join#invite=`)).toBe(true);
      const cookie = (await hostContext.cookies()).find(
        ({ name }) => name === '__Host-ryevo_session',
      );
      expect([cookie?.secure, cookie?.httpOnly, cookie?.sameSite, cookie?.path]).toEqual([
        true,
        true,
        'Lax',
        '/',
      ]);
      expect(
        await host.evaluate(() =>
          (window as RoomTestWindow).roomTestSocket?.url.startsWith(
            `wss://${location.host}/ws/v1/rooms/`,
          ),
        ),
      ).toBe(true);
    }
    const code = await host.getByLabel('Room code', { exact: true }).inputValue();
    const roomRoute = new URL(host.url()).pathname;
    const names = ['Lane', 'Ezra', 'Mina', 'Jules', 'Kim', 'Sam'];
    const friends: Page[] = [];
    for (const [i, context] of contexts.entries()) {
      const page = await context.newPage();
      friends.push(page);
      await page.goto(invite);
      const join = page.getByRole('dialog');
      await enroll(join, names[i], https);
      await join.getByLabel('Participation').selectOption('spectator');
      await join.getByRole('button', { name: 'Join room', exact: true }).click();
      await expect(page.getByText('Room connected', { exact: true })).toBeVisible();
    }
    const hostPanel = host.locator('.match-panel');
    const setup = host.getByRole('region', { name: 'Room settings' });
    const save = () => setup.getByRole('button', { name: 'Save room settings' }).click();
    const seat = (name: string) => setup.getByRole('checkbox', { name, exact: true });
    await sampleHeap();
    if (evidence)
      await host.getByRole('region', { name: 'Spectators', exact: true }).screenshot({
        path: info.outputPath('polish-lobby-roster.png'),
        animations: 'disabled',
      });
    await deny(friends[0], 'room.start_match', 'FORBIDDEN');
    await seat(names[0]).check();
    await seat(names[1]).check();
    await save();
    await expect(host.getByRole('heading', { name: 'Players 2/2', exact: true })).toBeVisible();
    await host.getByRole('button', { name: 'Game sound' }).click();
    await expect(host.getByRole('button', { name: 'Game sound' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    await ready(host, friends.slice(0, 2));
    await expect(hostPanel.getByText('Spectator · Host', { exact: true })).toBeVisible();
    await expect(
      host.getByRole('group', { name: 'Tic-Tac-Toe board' }).getByRole('button'),
    ).toHaveCount(0);
    await expect(friends[0].getByRole('group', { name: 'Tic-Tac-Toe board' })).toBeVisible();
    expect(
      await friends[0].evaluate(() => document.documentElement.scrollWidth <= innerWidth),
    ).toBe(true);
    if (evidence)
      await friends[0].locator('.match-panel').screenshot({
        path: info.outputPath('polish-mobile-board.png'),
        animations: 'disabled',
      });

    let resume = () => {};
    const reconnect = new Promise<void>((resolve) => {
      resume = resolve;
    });
    await friends[0].route('**/api/v1/rooms/*/membership', async (route) => {
      await reconnect;
      await route.continue();
    });
    await friends[0].evaluate(() =>
      (window as RoomTestWindow).roomTestSocket?.close(4000, 'Test connection break'),
    );
    try {
      await expect(hostPanel.getByText('Turn paused while a player reconnects')).toBeVisible();
    } finally {
      resume();
    }
    await expect(friends[0].getByText('Room connected', { exact: true })).toBeVisible();
    await boardMoves(
      [friends[0], friends[1]],
      [
        'Row 1, column 1 · Empty',
        'Row 2, column 1 · Empty',
        'Row 1, column 2 · Empty',
        'Row 2, column 2 · Empty',
        'Row 1, column 3 · Empty',
      ],
      'keyboard',
    );
    await expect(host.locator('.tic-cell.winning')).toHaveCount(3);
    await hostPanel.screenshot({
      path: info.outputPath('production-tic-tac-toe.png'),
      animations: 'disabled',
    });
    await expect(host.getByRole('heading', { name: 'Match results' })).toBeVisible();
    await host.getByRole('button', { name: 'Return to lobby' }).click();
    await expect(host.getByRole('heading', { name: 'Room lobby' })).toBeVisible();
    await sampleHeap();

    await setup.getByLabel('Game selection').selectOption('connect-four');
    await friends[2].setViewportSize({ width: 390, height: 700 });
    await friends[3].setViewportSize({ width: 360, height: 640 });
    await seat(names[0]).uncheck();
    await seat(names[1]).uncheck();
    await seat(names[2]).check();
    await seat(names[3]).check();
    await save();
    await expect(host.getByText('Selected game: Four in a Row')).toBeVisible();
    await expect(
      friends[0].getByRole('region', { name: 'Spectators' }).getByText(names[0], { exact: true }),
    ).toBeVisible();
    await host.getByRole('button', { name: 'Light theme' }).click();
    await expect(host.locator('html')).toHaveAttribute('data-theme', 'light');
    await ready(host, [friends[2], friends[3]]);
    expect(
      await friends[2].evaluate(() => document.documentElement.scrollWidth <= innerWidth),
    ).toBe(true);
    const firstDrop = await friends[2]
      .getByRole('button', { name: 'Drop in column 1' })
      .boundingBox();
    expect(firstDrop?.height).toBeGreaterThanOrEqual(44);
    expect(firstDrop?.width).toBeGreaterThanOrEqual(24);
    await expect(host.getByRole('button', { name: /Drop in column/ })).toHaveCount(0);
    await boardMoves(
      [friends[2], friends[3]],
      [
        'Drop in column 1',
        'Drop in column 2',
        'Drop in column 1',
        'Drop in column 2',
        'Drop in column 1',
        'Drop in column 2',
        'Drop in column 1',
      ],
      'touch',
    );
    await expect(host.locator('.disc-slot.winning')).toHaveCount(4);
    await hostPanel.screenshot({
      path: info.outputPath('production-four-in-a-row.png'),
      animations: 'disabled',
    });
    await expect(host.getByRole('heading', { name: 'Match results' })).toBeVisible();
    await host.getByRole('button', { name: 'Return to lobby' }).click();
    await expect(host.getByRole('heading', { name: 'Room lobby' })).toBeVisible();
    await sampleHeap();

    await setup.getByLabel('Game selection').selectOption('trivia');
    await setup.getByLabel('Player limit').fill('6');
    for (const i of [0, 1, 4, 5]) await seat(names[i]).check();
    await setup.getByLabel('Question count').selectOption('5');
    await setup.getByLabel('Reveal in seconds').fill('2');
    await setup.getByLabel('Intermission in seconds').fill('0');
    await save();
    await expect(host.getByRole('heading', { name: 'Players 6/6', exact: true })).toBeVisible();
    await ready(host, friends);
    await expect(host.getByRole('timer', { name: /^Round time left/ })).toBeVisible();
    expect(
      await friends[0].evaluate(() => document.documentElement.scrollWidth <= innerWidth),
    ).toBe(true);
    await deny(host, 'game.act', 'FORBIDDEN');
    const quizAnswer = (page: Page) =>
      page.getByRole('group', { name: 'Answer choices' }).getByRole('button').first();
    for (let round = 1; round <= 5; round++) {
      await expect(host.locator('.quiz-heading strong')).toHaveText(String(round), {
        timeout: 12_000,
      });
      await quizAnswer(friends[0]).tap();
      await expect(friends[0].getByText('Answer locked · A', { exact: true })).toBeVisible();
      await expect(host.getByText('1 of 6 locked', { exact: true })).toBeVisible();
      await expect(host.getByText('Correct answer', { exact: true })).toHaveCount(0);
      if (round === 1) {
        await friends[0].reload();
        await expect(friends[0].getByText('Answer locked · A', { exact: true })).toBeVisible();
        await expect(quizAnswer(friends[0])).toBeDisabled();
        await host.reload();
        await expect(host.getByRole('button', { name: 'Game sound' })).toHaveAttribute(
          'aria-pressed',
          'true',
        );
        await expect(hostPanel.getByText('Spectator · Host', { exact: true })).toBeVisible();
      }
      for (const page of friends.slice(1)) await quizAnswer(page).click();
      await expect(host.getByText('Correct answer', { exact: true })).toBeVisible();
      if (round === 1)
        await hostPanel.screenshot({
          path: info.outputPath('production-trivia.png'),
          animations: 'disabled',
        });
    }
    await expect(host.getByRole('heading', { name: 'Match results' })).toBeVisible();
    await expect(host.getByRole('list', { name: 'Final podium' })).toBeVisible();
    const audit = await host.evaluate(() => (window as RoomTestWindow).triviaWire);
    expect(audit).toMatchObject({ leaked: false, privateLocks: 0 });
    expect(audit?.opened).toBeGreaterThanOrEqual(5);
    expect(audit?.reveals).toBeGreaterThanOrEqual(5);
    for (const page of friends) {
      const playerAudit = await page.evaluate(() => (window as RoomTestWindow).triviaWire);
      expect(playerAudit?.leaked).toBe(false);
      expect(playerAudit?.privateLocks).toBeGreaterThan(0);
    }

    await host.getByRole('button', { name: 'Return to lobby' }).click();
    await expect(host.getByRole('heading', { name: 'Room lobby' })).toBeVisible();
    await sampleHeap();
    if (evidence) {
      const evidenceData = JSON.stringify({ catalogRequests, postGCHeapBytes: heap });
      console.info(evidenceData);
      await info.attach('Host browser measurements', {
        body: evidenceData,
        contentType: 'application/json',
      });
    }
    expect(new URL(host.url()).pathname === roomRoute).toBe(true);
    expect((await host.getByLabel('Room code', { exact: true }).inputValue()) === code).toBe(true);
    expect(
      (await host.getByLabel('Invitation link', { exact: true }).inputValue()) === invite,
    ).toBe(true);
  } finally {
    await Promise.all([hostContext, ...contexts].map((context) => context.close()));
  }
});

test('a playing host completes a board game and starts a fresh rematch', async ({
  browser,
  baseURL,
}) => {
  test.setTimeout(75_000);
  const https = baseURL?.startsWith('https:') ?? false;
  const hostContext = await browser.newContext({ baseURL, ignoreHTTPSErrors: https });
  const guestContext = await browser.newContext({
    baseURL,
    ignoreHTTPSErrors: https,
    viewport: { width: 390, height: 780 },
  });
  try {
    await observe(hostContext);
    const host = await hostContext.newPage();
    const guest = await guestContext.newPage();
    await host.goto('/');
    await host.getByRole('button', { name: 'How to play Four in a Row', exact: true }).click();
    await expect(host.getByRole('dialog', { name: 'Four in a Row' })).toBeVisible();
    await host.keyboard.press('Escape');
    await expect(host.getByRole('dialog')).toHaveCount(0);
    await host.getByRole('button', { name: 'Play Online: Four in a Row', exact: true }).click();
    const dialog = host.getByRole('dialog');
    await enroll(dialog, 'Bea', https);
    await dialog.getByRole('button', { name: 'Create room', exact: true }).click();
    await expect(host.getByText('Play & Host', { exact: true })).toBeVisible();
    const roomPath = new URL(host.url()).pathname;
    const link = await host.getByLabel('Invitation link', { exact: true }).inputValue();
    await guest.goto(link);
    const join = guest.getByRole('dialog');
    await enroll(join, 'Ash', https);
    await join.getByRole('button', { name: 'Join room', exact: true }).click();
    await expect(guest.getByText('Room connected', { exact: true })).toBeVisible();
    await ready(host, [host, guest]);
    await expect(host.getByText('Player · Host', { exact: true })).toBeVisible();
    const before = await host.evaluate(
      () => (window as RoomTestWindow).roomTestState?.room.match?.id,
    );
    await boardMoves(
      [host, guest],
      [
        'Drop in column 1',
        'Drop in column 2',
        'Drop in column 1',
        'Drop in column 2',
        'Drop in column 1',
        'Drop in column 2',
        'Drop in column 1',
      ],
    );
    await expect(host.getByRole('heading', { name: 'Match results' })).toBeVisible();
    const rematch = host.getByRole('button', { name: 'Rematch', exact: true });
    await expect(rematch).toBeDisabled();
    await host.getByRole('button', { name: 'Ready for rematch', exact: true }).click();
    await expect(host.getByText('Connected · Ready', { exact: true })).toHaveCount(1);
    await guest.getByRole('button', { name: 'Ready for rematch', exact: true }).click();
    await rematch.click();
    await expect(host.getByRole('heading', { name: 'Match in progress' })).toBeVisible();
    const after = await host.evaluate(
      () => (window as RoomTestWindow).roomTestState?.room.match?.id,
    );
    expect(!!after && after !== before).toBe(true);
    await host.getByRole('button', { name: 'End match', exact: true }).click();
    await host.getByRole('button', { name: 'End for everyone', exact: true }).click();
    await expect(guest.getByText('The host ended the match.')).toBeVisible();
    await host.getByRole('button', { name: 'Return to lobby' }).click();
    await expect(host.getByText('Play & Host', { exact: true })).toBeVisible();
    expect(new URL(host.url()).pathname === roomPath).toBe(true);
  } finally {
    await Promise.all([hostContext.close(), guestContext.close()]);
  }
});
