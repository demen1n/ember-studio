import { expect, test } from './studio';

test('Escape closes a dialog and the focus goes back, Tab stays inside', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await studio.typeSql('select 1');
  await page.keyboard.press('Control+Shift+KeyP');
  await page.keyboard.type('настройки');
  await page.keyboard.press('Enter');
  const dialog = page.getByRole('dialog', { name: 'Настройки' });
  await expect(dialog).toBeVisible();
  const inside = () => dialog.evaluate((d) => d.contains(document.activeElement));
  expect(await inside()).toBe(true);
  await page.keyboard.press('Shift+Tab');
  await expect(dialog.getByRole('button', { name: 'Закрыть' })).toBeFocused();
  await page.keyboard.press('Tab');
  expect(await inside()).toBe(true);
  await expect(dialog.getByRole('button', { name: 'Закрыть' })).not.toBeFocused();
  await page.keyboard.press('Escape');
  await expect(dialog).toHaveCount(0);
  await page.keyboard.type('+2');
  await expect(page.locator('.view-line').first()).toHaveText(/1\+2$/);
});

test('a dialog with a typed value asks before Escape drops it', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.button('Новое подключение').first().click();
  const dialog = page.getByRole('dialog', { name: 'Новое подключение' });
  await expect(dialog.getByLabel('Имя')).toBeFocused();
  await page.keyboard.type('Архив');
  await page.keyboard.press('Escape');
  await expect(dialog.getByRole('status')).toContainText('пропадёт');
  await page.keyboard.type('!');
  await expect(dialog.getByRole('status')).toHaveCount(0);
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  await expect(dialog).toHaveCount(0);
});

test('a connection is removed only after a yes', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  const row = page.locator('.picker li').filter({ hasText: 'Склад' });
  const remove = row.getByRole('button', { name: 'Удалить' });
  await row.hover();
  await remove.click();
  const dialog = page.getByRole('alertdialog', { name: 'Удалить подключение «Склад»?' });
  await expect(dialog.getByRole('button', { name: 'Отмена' })).toBeFocused();
  await page.keyboard.press('Escape');
  await expect(dialog).toHaveCount(0);
  await expect(page.getByRole('searchbox')).toBeFocused();
  expect(await studio.calls('DeleteProfile')).toEqual([]);

  await remove.click();
  await dialog.getByRole('button', { name: 'Удалить' }).click();
  await expect(dialog).toHaveCount(0);
  expect(await studio.calls('DeleteProfile')).toHaveLength(1);
});
