import { expect, test } from '@playwright/test';

test('independent guests can manage, reconnect to, and leave a live lobby', async ({
  browser,
  baseURL,
}) => {
  const hostContext = await browser.newContext({ baseURL, viewport: { width: 1280, height: 900 } });
  const playerContext = await browser.newContext({
    baseURL,
    viewport: { width: 390, height: 844 },
  });
  const watcherContext = await browser.newContext({ baseURL });
  try {
    await hostContext.addInitScript(() => {
      const clipboard = {
        writeText: async (value: string) => {
          document.documentElement.dataset.testClipboard = value;
        },
      };
      Object.defineProperty(navigator, 'clipboard', { value: clipboard });
    });
    await playerContext.addInitScript(() => {
      const NativeSocket = window.WebSocket;
      window.WebSocket = class extends NativeSocket {
        constructor(url: string | URL, protocols?: string | string[]) {
          super(url, protocols);
          if (String(url).includes('/ws/v1/rooms/')) {
            (window as Window & { testRoomSocket?: WebSocket }).testRoomSocket = this;
            this.addEventListener('message', (event: MessageEvent<string>) => {
              const flags = document.documentElement.dataset;
              if (
                flags.testSkipAck === 'yes' &&
                JSON.parse(event.data).type === 'command.accepted'
              ) {
                delete flags.testSkipAck;
                event.stopImmediatePropagation();
              }
            });
          }
        }
      };
    });
    const host = await hostContext.newPage();
    const player = await playerContext.newPage();
    const watcher = await watcherContext.newPage();

    await host.goto('/');
    await host.getByRole('button', { name: 'Create Room', exact: true }).click();
    const create = host.getByRole('dialog');
    await create.getByLabel('Guest nickname').fill('Aria');
    await create.getByLabel('Participation').selectOption('spectator');
    await create.getByRole('button', { name: 'Create room', exact: true }).click();
    await expect(host.getByText('Room connected', { exact: true })).toBeVisible();
    await expect(host.getByRole('heading', { name: 'Players 0/2', exact: true })).toBeVisible();
    await expect(host.getByText('Spectate & Host', { exact: true })).toBeVisible();
    const invite = await host.getByLabel('Invitation link', { exact: true }).inputValue();
    const code = await host.getByLabel('Room code', { exact: true }).inputValue();
    await host.getByRole('button', { name: 'Copy room code', exact: true }).click();
    await expect(host.getByText('Room code copied.')).toBeVisible();
    expect(
      await host.evaluate(
        (expected) => document.documentElement.dataset.testClipboard === expected,
        code,
      ),
    ).toBe(true);
    await host.getByRole('button', { name: 'Copy invitation link', exact: true }).click();
    await expect(host.getByText('Invitation link copied.')).toBeVisible();
    expect(
      await host.evaluate(
        (expected) => document.documentElement.dataset.testClipboard === expected,
        invite,
      ),
    ).toBe(true);

    await player.goto(invite);
    const join = player.getByRole('dialog');
    await join.getByLabel('Guest nickname').fill('Sam');
    await join.getByRole('button', { name: 'Join room', exact: true }).click();
    await expect(player.getByText('Room connected', { exact: true })).toBeVisible();
    await expect(player).not.toHaveURL(/#invite=/);
    await expect(
      host.getByRole('region', { name: 'Players', exact: true }).getByText('Sam', { exact: true }),
    ).toBeVisible();
    await expect(player.getByRole('region', { name: 'Room settings', exact: true })).toHaveCount(0);

    await watcher.goto('/');
    await watcher.getByRole('button', { name: 'Join Room', exact: true }).click();
    const joinByCode = watcher.getByRole('dialog');
    await joinByCode.getByLabel('Guest nickname').fill('Lee');
    await joinByCode.getByLabel('Room code').fill(code);
    await joinByCode.getByLabel('Participation').selectOption('spectator');
    await joinByCode.getByRole('button', { name: 'Join room', exact: true }).click();
    await expect(watcher.getByText('Room connected', { exact: true })).toBeVisible();
    await expect(host.getByRole('heading', { name: 'Spectators 2/8' })).toBeVisible();

    await host.getByLabel('Game selection').selectOption('trivia');
    await host.getByLabel('Player limit').fill('4');
    await host.getByLabel('Spectator limit').fill('5');
    await host.getByRole('button', { name: 'Save room settings' }).click();
    await expect(player.getByText('Selected game: Multiplayer Trivia')).toBeVisible();
    await expect(watcher.getByRole('heading', { name: 'Spectators 2/5' })).toBeVisible();
    await player.getByRole('button', { name: 'Switch to spectator' }).click();
    await expect(host.getByRole('heading', { name: 'Players 0/4' })).toBeVisible();
    await player.getByRole('button', { name: 'Switch to player' }).click();
    await expect(player.getByRole('button', { name: 'Mark ready', exact: true })).toBeEnabled();
    await player.evaluate(() => {
      document.documentElement.dataset.testSkipAck = 'yes';
    });
    await player.getByRole('button', { name: 'Mark ready', exact: true }).click();
    await expect(host.getByText('Connected · Ready', { exact: true })).toBeVisible();
    await expect(player.getByRole('alert')).toContainText('The room did not confirm the action.');
    await expect(player.getByRole('button', { name: 'Mark not ready' })).toBeEnabled();

    let release = () => {};
    const gate = new Promise<void>((resolve) => {
      release = resolve;
    });
    await player.route('**/api/v1/rooms/*/membership', async (route) => {
      await gate;
      await route.continue();
    });
    await player.evaluate(() => {
      const socket = (window as Window & { testRoomSocket?: WebSocket }).testRoomSocket;
      if (!socket || socket.readyState !== WebSocket.OPEN)
        throw new Error('Room transport is not connected');
      socket.close(4000, 'Test transport interruption');
    });
    try {
      await expect(player.getByText('Connection lost. Reconnecting automatically…')).toBeVisible();
      await expect(host.getByText('Reconnecting · Ready', { exact: true })).toBeVisible();
    } finally {
      release();
    }
    await expect(player.getByText('Room connected', { exact: true })).toBeVisible();
    await playerContext.setOffline(true);
    await expect(
      player.getByText('You’re offline. Ryevo will reconnect when your network returns.'),
    ).toBeVisible();
    await expect(player.getByRole('button', { name: 'Mark not ready' })).toBeDisabled();
    await playerContext.setOffline(false);
    await expect(player.getByText('Room connected', { exact: true })).toBeVisible();
    await player.reload();
    await expect(player.getByRole('button', { name: 'Mark not ready' })).toBeVisible();
    expect(
      await player.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
    ).toBe(true);

    await player.getByRole('button', { name: 'Leave room' }).click();
    await expect(player.getByText('You left the room', { exact: true })).toBeVisible();
    await expect(host.getByRole('heading', { name: 'Players 0/4' })).toBeVisible();
    await host.getByRole('button', { name: 'Transfer host to Lee' }).click();
    await expect(watcher.getByRole('region', { name: 'Room settings', exact: true })).toBeVisible();
    await expect(host.getByRole('region', { name: 'Invite guests', exact: true })).toHaveCount(0);
    await watcher.getByRole('button', { name: 'Remove Aria' }).click();
    await expect(
      host.getByText('The host removed you from this room', { exact: true }),
    ).toBeVisible();
    await watcher.getByRole('button', { name: 'Close room', exact: true }).click();
    await watcher.getByRole('button', { name: 'Close for everyone' }).click();
    await expect(watcher.getByText('The host closed the room', { exact: true })).toBeVisible();
  } finally {
    await Promise.all([hostContext.close(), playerContext.close(), watcherContext.close()]);
  }
});
