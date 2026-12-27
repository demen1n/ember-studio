import { expect, test } from './studio';

test('the structure goes to a file or to a script tab', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  const open = async () => {
    await page.locator('.app-status-conn').click();
    await page.getByRole('menuitem', { name: 'Извлечь структуру…' }).click();
  };
  const dialog = studio.dialog('Извлечь структуру «Склад»');

  await open();
  await dialog.getByRole('button', { name: 'В файл…' }).click();
  const saved = studio.dialog('Структура сохранена');
  await expect(saved).toContainText('/tmp/structure.sql');
  await expect(saved).toContainText('сортировки не извлекаются');
  await saved.getByRole('button', { name: 'Закрыть' }).click();

  await open();
  await dialog.getByLabel('Права (GRANT)').uncheck();
  await dialog.getByRole('button', { name: 'Во вкладку' }).click();
  await expect(dialog).toBeHidden();
  await expect(studio.tab('структура.sql')).toBeVisible();
  await expect(page.locator('.monaco-editor:visible').first()).toContainText('CREATE TABLE GOODS');

  const calls = await studio.calls('ExtractSchema');
  expect(calls.map((c) => c.args[2])).toEqual([
    { grants: true, toFile: true },
    { grants: false, toFile: false },
  ]);
});
