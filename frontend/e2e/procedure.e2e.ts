import { expect, test } from './studio';

test('a procedure runs from the tree, with types and defaults of its parameters', async ({
  studio,
}) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Процедуры' }).click();
  await studio.tree('P_RECALC').click({ button: 'right' });
  await page.getByRole('menuitem', { name: 'Выполнить…' }).click();

  const dialog = studio.dialog('Параметры');
  await expect(dialog).toContainText('INTEGER, по умолчанию 5');
  await expect(dialog.getByLabel(':ID')).toHaveValue('5');
  await dialog.getByLabel(':ID').fill('7');
  await page.keyboard.press('Enter');

  await expect(studio.cell(0, 1)).toBeVisible();
  const [run] = await studio.calls('Execute');
  expect(run?.args[2]).toContain('SELECT * FROM P_RECALC(');
  expect(run?.args[3]).toEqual({ ID: '7' });
  expect(await studio.calls('Commit')).toEqual([]);

  // The next run offers the last value, not the default.
  await page.keyboard.press('F9');
  await expect(dialog.getByLabel(':ID')).toHaveValue('7');
});

test('F9 in the procedure editor opens its call, but not of a changed text', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Процедуры' }).click();
  await studio.tree('P_RECALC').dblclick();
  await page.locator('.monaco-editor:visible').first().click();
  await page.keyboard.press('F9');
  const dialog = studio.dialog('Параметры');
  await dialog.getByRole('button', { name: 'Отмена' }).click();
  expect(await studio.calls('Execute')).toEqual([]);

  await studio.tab('P_RECALC').first().click();
  await studio.typeSql('CREATE PROCEDURE X');
  await page.keyboard.press('F9');
  await expect(page.getByText('Сначала скомпилируйте')).toBeVisible();
  expect(await studio.calls('ProcedureCall')).toHaveLength(1);
});
