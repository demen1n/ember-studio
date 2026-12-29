import { expect, test } from './studio';

test('the facts for a report are copied, a new version is asked for by a button', async ({
  studio,
}) => {
  const { page } = studio;
  await studio.open({ latest: 'v0.14.0' });
  await page.locator('.app-status').getByRole('button', { name: 'Ember' }).click();
  await page.getByRole('menuitem', { name: 'О программе, версия v0.13.0…' }).click();

  const dialog = studio.dialog('Ember Studio');
  await expect(dialog).toContainText('Windows 11 (10.0.26100), amd64');
  await dialog.getByRole('button', { name: 'Копировать сведения' }).click();
  await expect(dialog.getByRole('button', { name: 'Скопировано' })).toBeVisible();
  expect(await page.evaluate(() => window.e2e.clipboard)).toEqual([
    'Ember Studio\nВерсия: v0.13.0\nСистема: Windows 11 (10.0.26100), amd64\nWebView2: 143.0.3650.96\nGo: go1.27',
  ]);

  expect(await studio.calls('CheckUpdate')).toHaveLength(0); // never by itself
  await dialog.getByRole('button', { name: 'Проверить новую версию' }).click();
  await expect(dialog.getByRole('status')).toHaveText('Вышла версия v0.14.0.');
  await dialog.getByRole('button', { name: 'Страница загрузки…' }).click();
  await dialog.getByRole('button', { name: 'Сообщить об ошибке…' }).click();
  expect((await studio.calls('OpenPage')).map((c) => c.args)).toEqual([['releases'], ['issue']]);

  await page.keyboard.press('Escape');
  await expect(dialog).toBeHidden();
});

test('without an answer about the version the page of releases is offered', async ({ studio }) => {
  await studio.open({ failures: { CheckUpdate: 1 } });
  await studio.connect('Склад');
  await studio.page.keyboard.press('Control+Shift+KeyP');
  await studio.page.keyboard.type('о программе');
  await studio.page.keyboard.press('Enter');
  const dialog = studio.dialog('Ember Studio');
  const releases = dialog.getByRole('button', { name: 'Страница загрузки…' });
  await expect(releases).toBeHidden();

  const check = dialog.getByRole('button', { name: 'Проверить новую версию' });
  await check.click();
  await expect(dialog.locator('.status-error')).toBeVisible();
  await expect(releases).toBeVisible();
  await check.click();
  await expect(dialog.getByRole('status')).toHaveText('У вас последняя версия.');
  await expect(releases).toBeHidden();
});

test('a crash of the previous run is told about at the start', async ({ studio }) => {
  await studio.open({ crashedAt: '2026-12-28T22:34:15Z' });
  const banner = studio.page.locator('.error-banner');
  await expect(banner).toContainText('В прошлый раз программа аварийно завершилась');
  await banner.getByRole('button', { name: 'Папка с логами' }).click();
  expect(await studio.calls('OpenLogs')).toHaveLength(1);
  await banner.getByRole('button', { name: 'Скрыть' }).click();
  await expect(banner).toBeHidden();
});
