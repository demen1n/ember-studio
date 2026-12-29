import { expect, test } from './studio';

test('the status bar tells whether the connection is encrypted', async ({ studio }) => {
  const bar = studio.page.locator('.app-status');
  await studio.open();
  await studio.connect('Склад');
  await expect(bar).toContainText('шифрование ChaCha64');
  await expect(bar.getByText('без шифрования')).toHaveCount(0);
});

test('a connection that is not encrypted stands out', async ({ studio }) => {
  const bar = studio.page.locator('.app-status');
  await studio.page.setViewportSize({ width: 900, height: 700 }); // no room for the rest
  await studio.open();
  await studio.connect('Бухгалтерия');
  await expect(bar.getByText('без шифрования')).toBeVisible();
});

test('a profile may require encryption', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.button('Новое подключение').first().click();
  const dialog = page.getByRole('dialog', { name: 'Новое подключение' });
  await dialog.getByLabel('Требовать шифрование').check();
  await dialog.getByRole('button', { name: 'Проверить подключение' }).click();
  await expect(dialog).toContainText('шифрование ChaCha64');
  const [call] = await studio.calls('TestConnection');
  expect(call?.args[0]).toMatchObject({ requireCrypt: true });
});
