import { expect, test } from '@playwright/test';

test('only the newest tab controls a guest’s existing membership', async ({ browser, baseURL }) => {
  const context = await browser.newContext({ baseURL });
  try {
    const first = await context.newPage();
    await first.goto('/');
    await first.getByRole('button', { name: 'Create Room', exact: true }).click();
    const dialog = first.getByRole('dialog');
    await dialog.getByLabel('Guest nickname').fill('Rin');
    await dialog.getByRole('button', { name: 'Create room', exact: true }).click();
    await expect(first.getByText('Room connected', { exact: true })).toBeVisible();
    await expect(first.getByText('Play & Host', { exact: true })).toBeVisible();

    const second = await context.newPage();
    await second.goto(first.url());
    await expect(second.getByText('Room connected', { exact: true })).toBeVisible();
    await expect(
      first.getByText('Connection replaced by another tab', { exact: true }),
    ).toBeVisible();
    await expect(second.getByRole('heading', { name: 'Players 1/2', exact: true })).toBeVisible();
    await expect(second.getByText('Rin', { exact: true })).toHaveCount(1);
    await expect(second.getByText('Play & Host', { exact: true })).toBeVisible();
    await first.getByRole('button', { name: 'Reconnect this tab', exact: true }).click();
    await expect(first.getByText('Room connected', { exact: true })).toBeVisible();
    await expect(
      second.getByText('Connection replaced by another tab', { exact: true }),
    ).toBeVisible();
  } finally {
    await context.close();
  }
});
