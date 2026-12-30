import type { Studio } from './studio';
import { expect, test } from './studio';

async function openBackups(studio: Studio) {
  await studio.page.locator('.app-status').getByRole('button', { name: 'Ember' }).click();
  await studio.page.getByRole('menuitem', { name: 'Резервные копии…' }).click();
  return studio.dialog('Резервные копии').first();
}

test('a copy is made, its folder is chosen, daily copies are switched off', async ({ studio }) => {
  await studio.open();
  const dialog = await openBackups(studio);
  await expect(dialog).toContainText('вместе с паролями');
  await expect(dialog.locator('.backups-item')).toHaveCount(1);
  await dialog.getByRole('button', { name: 'Сделать копию сейчас' }).click();
  await expect(dialog.locator('.backups-item')).toHaveCount(2);

  await dialog.getByRole('button', { name: 'Выбрать папку…' }).click();
  await expect(dialog.getByRole('button', { name: 'По умолчанию' })).toBeVisible();
  await dialog.getByLabel('Делать копию каждый день').uncheck();
  await expect
    .poll(async () => (await studio.calls('SaveSettings')).at(-1)?.args[0])
    .toMatchObject({ backupDir: 'D:\\safe', backupsOff: true });
});

test('a restore closes the program after a question', async ({ studio }) => {
  await studio.open();
  const dialog = await openBackups(studio);
  await dialog.getByRole('button', { name: 'Восстановить…' }).click();
  await studio.button('Восстановить и закрыть программу').click();
  await expect.poll(() => studio.calls('Quit')).toHaveLength(1);
  expect((await studio.calls('RestoreBackup'))[0]?.args).toEqual([
    'ember-studio-20261228-080000.zip',
  ]);
});

test('a restore waits for uncommitted changes', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.run('update goods set price = 1');
  const dialog = await openBackups(studio);
  await dialog.getByRole('button', { name: 'Восстановить…' }).click();
  await expect(studio.button('Восстановить и закрыть программу')).toBeDisabled();
  await studio.page.keyboard.press('Escape');
  await expect(dialog).toBeVisible();
});

test('the start tells about a restore, and a failed daily copy is told about', async ({
  studio,
}) => {
  await studio.open({ restored: { done: true, error: '' } });
  const news = studio.page.locator('.news-banner');
  await expect(news).toContainText('Данные восстановлены');
  await news.getByRole('button', { name: 'Скрыть' }).click();
  await expect(news).toBeHidden();

  await studio.emit('backup:failed', 'диск недоступен');
  const banner = studio.page.locator('.error-banner');
  await expect(banner).toContainText('Резервная копия не сделана: диск недоступен');
  await studio.emit('backup:failed', '');
  await expect(banner).toBeHidden();
});

test('the history is searched in all connections', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.section('История').click();
  const older = studio.page.getByText('select 2 from older');
  await expect(studio.page.getByText('select 1 from old')).toBeVisible();
  await expect(older).toBeHidden();
  await studio.page.getByLabel('Все подключения').check();
  await expect(older).toBeVisible();
  await expect(studio.page.getByRole('gridcell', { name: 'удалено' })).toBeVisible();

  await studio.page.getByLabel('С даты').fill('2025-01-01');
  await studio.page.getByLabel('Без повторов').check();
  await expect
    .poll(async () => (await studio.calls('History')).at(-1)?.args[1])
    .toEqual({ text: '', all: true, from: '2025-01-01', to: '', unique: true });
});
