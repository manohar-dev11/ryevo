import { expect, test, type Page } from '@playwright/test';

async function fillGuest(page: Page, name: string) {
  const dialog = page.getByRole('dialog');
  await dialog.getByLabel('Guest nickname').fill(name);
  const code = dialog.getByLabel('Alpha access code');
  if (await code.isVisible()) await code.fill(Buffer.alloc(32).toString('base64'));
}

test('private practice plays, restores a seat, and rematches on a narrow screen', async ({
  page,
}, info) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.goto('/');
  await page.getByRole('button', { name: 'Light theme', exact: true }).click();
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
  const practice = page.getByRole('button', { name: 'Play vs Computer: Tic-Tac-Toe' });
  await practice.focus();
  await practice.press('Enter');
  const dialog = page.getByRole('dialog');
  await expect(dialog.getByRole('heading', { name: 'Play vs Computer' })).toBeVisible();
  await expect(dialog.getByLabel('Guest nickname')).toHaveValue('Player');
  await fillGuest(page, 'Solo Guest');
  await dialog.getByLabel('Computer difficulty').selectOption('hard');
  await dialog.getByLabel('Reaction delay (ms)').fill('600');
  await dialog.getByRole('button', { name: 'Open practice room' }).click();
  await expect(page.getByText('Private practice', { exact: true })).toBeVisible();
  await expect(page.getByText('Computer · Hard · Ready')).toBeVisible();
  await expect(page.getByText('Not ready', { exact: false })).toHaveCount(0);
  await expect(page.getByRole('region', { name: 'Invite guests' })).toHaveCount(0);
  const room = page.url();
  const settings = page.getByRole('region', { name: 'Practice settings' });
  await settings.getByLabel('Turn timer').selectOption('0');
  await settings.getByRole('button', { name: 'Save practice settings' }).click();
  const start = page.getByRole('button', { name: 'Start practice' });
  await expect(start).toBeEnabled();
  if (process.env.RYEVO_BROWSER_EVIDENCE === '1') {
    await page.evaluate(() => window.scrollTo(0, 0));
    await page.screenshot({
      path: info.outputPath('production-computer-practice-lobby.png'),
      fullPage: true,
    });
  }
  await start.click();
  await expect(page.getByRole('heading', { name: 'Match in progress' })).toBeVisible();
  const board = page.getByRole('group', { name: 'Tic-Tac-Toe board' });
  const empty = board.getByRole('button', { name: /Empty/ });
  await expect(page.getByText('Your turn', { exact: true })).toBeVisible();
  const before = await empty.count();
  await empty.first().click();
  await expect(page.getByText('Computer 1 is thinking…')).toBeVisible();
  await expect(empty).toHaveCount(before - 2);
  await page.reload();
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
  await expect(page.getByText('Your turn', { exact: true })).toBeVisible();
  await expect(empty).toHaveCount(before - 2);
  expect(page.url()).toBe(room);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
  await page.getByRole('button', { name: 'End match', exact: true }).click();
  await page.getByRole('button', { name: 'End for everyone' }).click();
  await expect(page.getByText('Practice result', { exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Rematch', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Match in progress' })).toBeVisible();
  await page.getByRole('button', { name: 'Back to games' }).click();
  await expect(page.getByRole('heading', { name: 'Discover games' })).toBeVisible();
});

test('a spectating host manages two computers and watches a complete draw', async ({
  browser,
  page,
}, info) => {
  await page.goto('/');
  await page.getByRole('button', { name: 'Play Online: Tic-Tac-Toe' }).click();
  await fillGuest(page, 'Watch Host');
  const entry = page.getByRole('dialog');
  await entry.getByLabel('Participation').selectOption('spectator');
  await entry.getByRole('button', { name: 'Create room', exact: true }).click();

  const add = page.getByRole('button', { name: 'Add Computer Player', exact: true });
  for (const name of ['Atlas', 'Orbit']) {
    await add.click();
    const form = page.getByRole('dialog', { name: 'Add Computer Player' });
    await form.getByLabel('Computer name').fill(name);
    await form.getByLabel('Computer difficulty').selectOption('expert');
    await form.getByLabel('Reaction delay (ms)').fill('250');
    await form.getByRole('button', { name: 'Add computer', exact: true }).click();
    await expect(form).toHaveCount(0);
  }
  await expect(add).toBeDisabled();
  await expect(page.getByRole('button', { name: 'Transfer host to Atlas' })).toHaveCount(0);
  await page.getByRole('button', { name: 'Remove Orbit' }).click();
  await expect(add).toBeEnabled();
  await add.click();
  const form = page.getByRole('dialog', { name: 'Add Computer Player' });
  await form.getByLabel('Computer difficulty').selectOption('expert');
  await form.getByLabel('Reaction delay (ms)').fill('250');
  await form.getByRole('button', { name: 'Add computer', exact: true }).click();
  await page.getByRole('button', { name: 'Edit Computer 3' }).click();
  const edit = page.getByRole('dialog', { name: 'Edit Computer Player' });
  await edit.getByLabel('Computer name').fill('Orbit');
  await edit.getByRole('button', { name: 'Save computer' }).click();
  await expect(
    page.getByRole('region', { name: 'Players' }).getByText('Computer · Expert · Ready'),
  ).toHaveCount(2);

  const context = await browser.newContext({ colorScheme: 'dark' });
  try {
    const watcher = await context.newPage();
    await watcher.goto(await page.getByLabel('Invitation link').inputValue());
    await fillGuest(watcher, 'Watch Guest');
    const join = watcher.getByRole('dialog');
    await join.getByLabel('Participation').selectOption('spectator');
    await join.getByRole('button', { name: 'Join room', exact: true }).click();
    await expect(watcher.getByText('Room connected')).toBeVisible();
    await expect(
      watcher.getByRole('button', { name: 'Add Computer Player', exact: true }),
    ).toHaveCount(0);
    await page.getByRole('button', { name: 'Start match', exact: true }).click();
    const board = watcher.getByRole('group', { name: 'Tic-Tac-Toe board' });
    await expect(board).toBeVisible();
    await expect(board.getByRole('button')).toHaveCount(0);
    if (process.env.RYEVO_BROWSER_EVIDENCE === '1') {
      await watcher
        .locator('.match-panel')
        .screenshot({ path: info.outputPath('spectator-computer-match.png') });
    }
    await expect(watcher.getByText('The match ended in a draw.')).toBeVisible({ timeout: 12_000 });
    await expect(
      watcher.locator('.score-board').getByText('Computer', { exact: true }),
    ).toHaveCount(2);
    await page.getByRole('button', { name: 'Return to lobby' }).click();
    await expect(watcher.getByRole('heading', { name: 'Room lobby' })).toBeVisible();
    await expect(
      watcher.getByRole('region', { name: 'Players' }).getByText('Computer · Expert · Ready'),
    ).toHaveCount(2);
  } finally {
    await context.close();
  }
});
