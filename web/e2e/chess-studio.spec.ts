import { expect, test } from '@playwright/test';

test('Stockfish practice and responsive board preferences', async ({ page }, info) => {
  await page.addInitScript(() => {
    const animate = Element.prototype.animate;
    Element.prototype.animate = function (...args) {
      if (this.classList.contains('piece')) {
        const root = document.documentElement;
        root.dataset.chessSlides = String(Number(root.dataset.chessSlides ?? 0) + 1);
      }
      return animate.apply(this, args);
    };
  });
  await page.goto('/');
  await page.getByRole('link', { name: 'Open Chess studio' }).click();
  await expect(page.getByRole('heading', { name: 'Chess', exact: true })).toBeVisible();
  await page.getByRole('link', { name: 'Play vs Computer' }).click();
  await expect(page.getByRole('heading', { name: 'Play vs Computer' })).toBeVisible();
  await page.getByRole('button', { name: 'Start practice' }).click();
  await page.getByRole('button', { name: 'e2, white pawn' }).click();
  const started = performance.now();
  await page.getByRole('button', { name: 'e4, empty' }).click();
  await expect(page.getByRole('region', { name: 'Move history' }).locator('li')).toHaveCount(2, {
    timeout: 20000,
  });
  console.log(
    'Natural practice reply visible after',
    Math.round(performance.now() - started),
    'ms',
  );
  expect(performance.now() - started).toBeGreaterThanOrEqual(1400);
  await expect(page.locator('html')).toHaveAttribute('data-chess-slides', '2');
  await page.getByRole('button', { name: 'Zen Mode' }).click();
  await expect(page.getByRole('region', { name: 'Move history' })).toBeHidden();
  await page.getByRole('button', { name: 'Exit Zen' }).click();
  await page.getByRole('button', { name: 'Fullscreen', exact: true }).click();
  await expect(page.getByRole('button', { name: 'Exit fullscreen' })).toBeVisible();
  await page.getByRole('button', { name: 'Exit fullscreen' }).click();
  await page.evaluate(() => window.scrollTo(0, 0));
  await page.screenshot({ path: info.outputPath('chess-desktop.png'), fullPage: true });
  await page.setViewportSize({ width: 390, height: 844 });
  await page.getByText('Chess settings', { exact: true }).click();
  await page.getByLabel('Board theme').selectOption('Ocean Blue');
  await page.getByRole('button', { name: 'Pieces', exact: true }).click();
  const board = page.getByRole('group', { name: 'Chessboard', exact: true }).first();
  for (const set of ['Minimal', 'Neo', 'Wooden', 'Fantasy', 'Modern']) {
    await page.getByLabel('Piece set').selectOption(set);
    await expect(board.locator(`[data-piece-set="${set}"]`)).toHaveCount(32);
  }
  expect(await board.locator('[data-square]').first().getAttribute('data-square')).toBe('a8');
  await page.getByRole('button', { name: 'Flip board' }).click();
  expect(await board.locator('[data-square]').first().getAttribute('data-square')).toBe('h1');
  const box = await board.boundingBox();
  expect(Math.abs(box!.width - box!.height)).toBeLessThan(2);
  const sizes = await board.locator('[data-square]').evaluateAll((squares) =>
    squares.map((square) => {
      const box = square.getBoundingClientRect();
      return Math.abs(box.width - box.height);
    }),
  );
  expect(Math.max(...sizes)).toBeLessThan(2);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
  await page.evaluate(() => window.scrollTo(0, 0));
  await page.screenshot({ path: info.outputPath('chess-mobile.png'), fullPage: true });
  await page.getByRole('button', { name: 'Take back' }).click();
  await expect(page.getByRole('button', { name: 'e2, white pawn' })).toBeVisible();
  await expect(page.getByRole('region', { name: 'Move history' }).locator('li')).toHaveCount(0);
  await page.reload();
  await page.getByText('Chess settings', { exact: true }).click();
  await page.getByRole('button', { name: 'Pieces', exact: true }).click();
  await expect(page.getByLabel('Piece set')).toHaveValue('Modern');
});

test('real engine evaluates and reviews imported chess games', async ({ page }, info) => {
  const started = Date.now();
  const workers: string[] = [];
  page.on('worker', (worker) => workers.push(worker.url()));
  await page.goto('/chess/analysis');
  expect(workers).toEqual([]);
  await page.getByLabel('PGN or FEN').fill('1. e4 e5 2. Nf3 Nc6 *');
  await page.getByRole('button', { name: 'Import position' }).click();
  await expect(page.getByText('Position imported.')).toBeVisible();
  await page.getByRole('button', { name: 'Start analysis' }).click();
  await expect(page.getByLabel('Engine evaluations')).toContainText('Depth', { timeout: 20000 });
  await expect(page.getByText('Best move')).toBeVisible();
  expect(workers).toHaveLength(1);
  const reviewStart = Date.now();
  await page.getByRole('button', { name: 'Review recorded game' }).click();
  await expect(page.getByLabel('Review results').locator('li')).toHaveCount(4, { timeout: 20000 });
  console.log(
    'Chess analysis route through first result:',
    reviewStart - started,
    'ms. Four-ply review:',
    Date.now() - reviewStart,
    'ms.',
  );
  await page.screenshot({ path: info.outputPath('chess-analysis.png'), fullPage: true });
  await page.getByLabel('Import format').selectOption('fen');
  await page.getByLabel('PGN or FEN').fill('4k3/P7/8/8/8/8/8/4K3 w - - 0 1');
  await page.getByRole('button', { name: 'Import position' }).click();
  const from = page.getByRole('button', { name: 'a7, white pawn' });
  const to = page.getByRole('button', { name: 'a8, empty' });
  const src = (await from.boundingBox())!;
  const dst = (await to.boundingBox())!;
  await page.mouse.move(src.x + src.width / 2, src.y + src.height / 2);
  await page.mouse.down();
  await page.mouse.move(dst.x + dst.width / 2, dst.y + dst.height / 2, { steps: 5 });
  await page.mouse.up();
  await page.getByRole('button', { name: 'Knight', exact: true }).click();
  await expect(page.getByRole('button', { name: 'a8, white knight' })).toBeVisible();
});

test('touch drag plays a legal move without scrolling the board', async ({ browser }) => {
  const context = await browser.newContext({
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
  });
  try {
    const page = await context.newPage();
    await page.goto('/chess/analysis');
    const center = async (name: string) => {
      const b = (await page.getByRole('button', { name }).boundingBox())!;
      return { x: b.x + b.width / 2, y: b.y + b.height / 2 };
    };
    const from = await center('e2, white pawn');
    const to = await center('e4, empty');
    const touch = await context.newCDPSession(page);
    await touch.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [from] });
    await touch.send('Input.dispatchTouchEvent', { type: 'touchMove', touchPoints: [to] });
    await touch.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
    await expect(page.getByRole('button', { name: 'e4, white pawn' })).toBeVisible();
    expect(await page.evaluate(() => window.scrollY)).toBe(0);
  } finally {
    await context.close();
  }
});

test('practice takeback abandons the pending engine turn and annotations remain local', async ({
  page,
}) => {
  await page.goto('/chess/practice');
  await page.getByRole('button', { name: 'Start practice' }).click();
  const board = page.getByRole('group', { name: 'Chessboard', exact: true });
  const origin = board.getByRole('button', { name: 'e2, white pawn' });
  const target = board.getByRole('button', { name: 'e4, empty' });
  await board.scrollIntoViewIfNeeded();
  await target.click({ button: 'right' });
  await expect(target).toHaveClass(/\bmarked\b/);
  const sourceBox = (await origin.boundingBox())!;
  const targetBox = (await target.boundingBox())!;
  await page.mouse.move(sourceBox.x + sourceBox.width / 2, sourceBox.y + sourceBox.height / 2);
  await page.mouse.down({ button: 'right' });
  await page.mouse.move(targetBox.x + targetBox.width / 2, targetBox.y + targetBox.height / 2);
  await page.mouse.up({ button: 'right' });
  await expect(board.locator('svg.arrows path')).toHaveCount(1);
  await target.press('Escape');
  await expect(board.locator('svg.arrows path')).toHaveCount(0);

  await origin.click();
  await target.click();
  await expect(page.getByText('Black · Thinking…')).toBeVisible();
  await page.getByRole('button', { name: 'Take back' }).click();
  await expect(origin).toBeVisible();
  await expect(page.getByRole('region', { name: 'Move history' }).locator('li')).toHaveCount(0);
  await expect.poll(() => page.workers().length).toBe(0);
});
