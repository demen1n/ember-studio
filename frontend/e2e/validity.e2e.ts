import { expect, test } from './studio';

test('a check finds what the server does not mark, the chosen compile again', async ({
  studio,
}) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.app-status-conn').click();
  await page.getByRole('menuitem', { name: 'Недействительные объекты' }).click();

  const view = page.locator('.validity-view');
  const rows = view.locator('tbody tr');
  await expect(rows).toHaveCount(1);
  await expect(rows).toContainText('Отмечен сервером');

  await view.getByRole('button', { name: 'Проверить все' }).click();
  await expect(view.getByRole('status')).toHaveText('Проверено: 2, не компилируются: 1');
  await expect(rows).toHaveCount(2);
  await expect(rows.first()).toContainText('Parameter mismatch');

  const compile = view.getByRole('button', { name: 'Перекомпилировать выбранные…' });
  await expect(compile).toBeDisabled();
  await view.getByLabel('Выбрать P_RECALC').check();
  await compile.click();
  const dialog = studio.dialog('Перекомпилировать объектов: 1?');
  await expect(dialog).toContainText('CREATE OR ALTER P_RECALC');
  expect(await studio.calls('RecompileObjects')).toHaveLength(1);
  await dialog.getByRole('button', { name: 'Перекомпилировать' }).click();
  await expect(rows.first()).toContainText('Перекомпилирован');
  const last = (await studio.calls('RecompileObjects'))[1]?.args;
  expect(last?.slice(2)).toEqual([[{ kind: 'procedure', name: 'P_RECALC' }], false]);
});
