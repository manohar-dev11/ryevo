import { expect, test, type BrowserContext } from '@playwright/test';

async function joinPlayer(context: BrowserContext, invite: string, name: string) {
  const page = await context.newPage();
  await page.goto(invite);
  const dialog = page.getByRole('dialog');
  await dialog.getByLabel('Guest nickname').fill(name);
  await dialog.getByRole('button', { name: 'Join room', exact: true }).click();
  await expect(page.getByText('Room connected', { exact: true })).toBeVisible();
  return page;
}

test('a spectating host runs, reconnects to, and switches matches in one room', async ({
  browser,
  baseURL,
}, info) => {
  const hostContext = await browser.newContext({ baseURL, viewport: { width: 1280, height: 900 } });
  const firstContext = await browser.newContext({ baseURL, viewport: { width: 320, height: 720 } });
  const secondContext = await browser.newContext({ baseURL });
  try {
    const host = await hostContext.newPage();
    await host.goto('/');
    await host.getByRole('button', { name: 'Create Room', exact: true }).click();
    const dialog = host.getByRole('dialog');
    await dialog.getByLabel('Guest nickname').fill('Rory');
    await dialog.getByLabel('Participation').selectOption('spectator');
    await dialog.getByRole('combobox', { name: 'Game', exact: true }).selectOption('engine-relay');
    await dialog.getByRole('button', { name: 'Create room', exact: true }).click();
    await expect(host.getByText('Room connected', { exact: true })).toBeVisible();
    const roomURL = host.url();
    const invite = await host.getByLabel('Invitation link', { exact: true }).inputValue();
    const first = await joinPlayer(firstContext, invite, 'Lane');
    const second = await joinPlayer(secondContext, invite, 'Ezra');
    const start = host.getByRole('button', { name: 'Start match', exact: true });
    await expect(start).toBeDisabled();
    await host.getByLabel('Action window in seconds').fill('25');
    await host.getByRole('button', { name: 'Save room settings' }).click();
    await expect(host.getByRole('button', { name: 'Save room settings' })).toBeEnabled();
    await first.getByRole('button', { name: 'Mark ready', exact: true }).click();
    await expect(host.getByText('Connected · Ready', { exact: true })).toHaveCount(1);
    await second.getByRole('button', { name: 'Mark ready', exact: true }).click();
    await expect(start).toBeEnabled();
    await start.click();
    await expect(host.getByRole('heading', { name: 'Match starting' })).toBeVisible();
    await expect(host.getByRole('timer', { name: /^Starts in/ })).toBeVisible();
    const hostMatch = host.locator('.match-panel');
    await expect(hostMatch.getByText('Spectator · Host', { exact: true })).toBeVisible();
    await expect(first.getByText('Your turn', { exact: true })).toBeVisible();
    await expect(first.getByText('Your private card')).toBeVisible();
    await expect(second.getByText('Your private card')).toBeVisible();
    await expect(second.getByRole('button', { name: 'Choose 3' })).toBeDisabled();
    await expect(host.getByText('Your private card')).toHaveCount(0);
    await expect(host.getByRole('button', { name: 'Choose 3' })).toHaveCount(0);
    expect(await first.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(
      true,
    );

    const play = first.getByRole('button', { name: 'Choose 1' });
    await play.focus();
    await first.keyboard.press('Enter');
    await expect(host.getByText('Simultaneous round')).toBeVisible();
    const active = info.outputPath('spectator-match.png');
    await hostMatch.screenshot({ path: active });
    await first.getByRole('button', { name: 'Choose 3' }).click();
    await expect(first.getByText('Your choice')).toBeVisible();
    await expect(host.getByText('Answers locked 1')).toBeVisible();
    await expect(host.getByText('Your choice')).toHaveCount(0);
    await expect(second.getByText('Your choice')).toHaveCount(0);
    await expect(host.getByText('Answer revealed')).toHaveCount(0);

    await first.reload();
    await expect(first.getByText('Your choice 3')).toBeVisible();
    await expect(first.getByRole('button', { name: 'Choose 3' })).toBeDisabled();
    await host.reload();
    await expect(hostMatch.getByText('Spectator · Host', { exact: true })).toBeVisible();
    await expect(host.getByText('Your private card')).toHaveCount(0);
    await second.getByRole('button', { name: 'Choose 2' }).click();
    await expect(host.getByRole('heading', { name: 'Match results' })).toBeVisible();
    await expect(host.getByText('Winning team 1')).toBeVisible();
    const final = info.outputPath('spectator-results.png');
    await hostMatch.screenshot({ path: final });

    const rematch = host.getByRole('button', { name: 'Rematch', exact: true });
    await expect(rematch).toBeDisabled();
    await first.getByRole('button', { name: 'Ready for rematch' }).click();
    await expect(host.getByText('Connected · Ready', { exact: true })).toHaveCount(1);
    await second.getByRole('button', { name: 'Ready for rematch' }).click();
    await expect(rematch).toBeEnabled();
    await rematch.click();
    await expect(host.getByRole('heading', { name: 'Match starting' })).toBeVisible();
    await host.getByRole('button', { name: 'End match', exact: true }).click();
    await host.getByRole('button', { name: 'End for everyone' }).click();
    await expect(host.getByText('The host ended the match.')).toBeVisible();
    await host.getByRole('button', { name: 'Return to lobby' }).click();
    await expect(second.getByRole('heading', { name: 'Room lobby' })).toBeVisible();
    await host.getByLabel('Game selection').selectOption('engine-duel');
    await host.getByRole('button', { name: 'Save room settings' }).click();
    await expect(second.getByText('Selected game: Engine duel')).toBeVisible();
    await first.getByRole('button', { name: 'Mark ready', exact: true }).click();
    await expect(host.getByText('Connected · Ready', { exact: true })).toHaveCount(1);
    await second.getByRole('button', { name: 'Mark ready', exact: true }).click();
    await start.click();
    await expect(first.getByText('Your turn', { exact: true })).toBeVisible();
    await expect(first.getByText('Your private card')).toHaveCount(0);
    await expect(host).toHaveURL(roomURL);

    await info.attach('Spectator following a live round', {
      path: active,
      contentType: 'image/png',
    });
    await info.attach('Spectator viewing scores and next-match controls', {
      path: final,
      contentType: 'image/png',
    });
  } finally {
    await Promise.all([hostContext.close(), firstContext.close(), secondContext.close()]);
  }
});
