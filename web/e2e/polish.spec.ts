import { expect, test } from '@playwright/test';

test('discovery, preferences and native dialogs reflow in both themes', async ({ page }, info) => {
  test.setTimeout(90_000);
  await page.addInitScript(() => {
    const create = AudioContext.prototype.createOscillator;
    AudioContext.prototype.createOscillator = function () {
      const root = document.documentElement;
      root.dataset.testTones = String(Number(root.dataset.testTones ?? 0) + 1);
      return create.call(this);
    };
  });
  await page.goto('/');
  await expect(
    page.getByRole('button', { name: 'Play Online: Tic-Tac-Toe', exact: true }),
  ).toBeEnabled();
  const allWidths = [320, 360, 390, 768, 1024, 1440, 1920];
  for (const theme of ['dark', 'light']) {
    await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
    for (const width of allWidths) {
      await page.setViewportSize({ width, height: 740 });
      expect(
        await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
        `${theme} at ${width}px`,
      ).toBe(true);
    }
    const contrast = await page.evaluate(() => {
      const tokens = getComputedStyle(document.documentElement);
      const luminance = (token: string) => {
        const value = tokens.getPropertyValue(token).trim().slice(1);
        const hex = value.length === 3 ? [...value].map((digit) => digit + digit).join('') : value;
        const channels = [0, 2, 4]
          .map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
          .map((v) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
        return channels[0] * 0.2126 + channels[1] * 0.7152 + channels[2] * 0.0722;
      };
      return [
        ['--text', '--surface'],
        ['--muted', '--surface'],
        ['--brand-text', '--hero-surface'],
      ].map(([front, back]) => {
        const a = luminance(front);
        const b = luminance(back);
        return (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
      });
    });
    for (const ratio of contrast) expect(ratio, `${theme} contrast`).toBeGreaterThanOrEqual(4.5);
    if (theme === 'dark') await page.getByRole('button', { name: 'Light theme' }).click();
  }
  await page.reload();
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
  await page.setViewportSize({ width: 390, height: 760 });
  await page.getByRole('searchbox', { name: 'Search games' }).fill('connect four');
  await expect(page.getByRole('heading', { name: 'Four in a Row' })).toBeVisible();
  await page.getByLabel('Game category').selectOption('Party Games');
  await expect(page.getByText('No games match your search and category.')).toBeVisible();
  await page.getByRole('button', { name: 'Show all games' }).click();
  await expect(page.getByRole('article')).toHaveCount(13);
  if (process.env.RYEVO_BROWSER_EVIDENCE === '1')
    await page.screenshot({
      path: info.outputPath('polish-mobile-discovery.png'),
      animations: 'disabled',
    });

  const gameSound = page.getByRole('button', { name: 'Game sound', exact: true });
  await expect(gameSound).toHaveAttribute('aria-pressed', 'false');
  await expect(page.locator('html')).not.toHaveAttribute('data-test-tones');
  await gameSound.click();
  const settings = page.getByLabel('Sound settings', { exact: true });
  await settings.click();
  const volume = page.getByRole('slider', { name: 'Game sound volume' });
  await volume.fill('27');
  await volume.press('Escape');
  await expect(settings).toBeFocused();
  await expect
    .poll(async () => Number(await page.locator('html').getAttribute('data-test-tones')))
    .toBeGreaterThan(0);
  await page.reload();
  await expect(gameSound).toHaveAttribute('aria-pressed', 'true');
  await settings.click();
  await expect(volume).toHaveValue('27');
  await volume.press('Escape');
  await gameSound.click();
  await expect(gameSound).toHaveAttribute('aria-pressed', 'false');

  const guideTrigger = page.getByRole('button', { name: 'How to play Tic-Tac-Toe' });
  await guideTrigger.click();
  await expect(page.getByRole('dialog', { name: 'Tic-Tac-Toe' })).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(guideTrigger).toBeFocused();
  const createTrigger = page.getByRole('button', { name: 'Create Room', exact: true });
  await createTrigger.click();
  const dialog = page.getByRole('dialog', { name: 'Create Room' });
  const nickname = dialog.getByLabel('Guest nickname');
  await nickname.fill('Touch keyboard');
  await page.setViewportSize({ width: 320, height: 292 });
  await expect(nickname).toBeFocused();
  expect(await dialog.evaluate((element) => element.scrollWidth <= element.clientWidth)).toBe(true);
  await dialog.getByRole('button', { name: 'Close dialog' }).click();
  await expect(createTrigger).toBeFocused();
  await page.setViewportSize({ width: 768, height: 360 });
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
});
