import { expect, test } from './studio';

test('a generator shows its value and gets another after the script is shown', async ({
  studio,
}) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Генераторы' }).click();
  await studio.tree('G_ID').dblclick();
  await expect(page.locator('.generator-value')).toHaveText('41');
  await expect(studio.button('Установить…')).toBeDisabled();
  await page.getByLabel('Новое значение').fill('100');
  await page.keyboard.press('Enter');

  const dialog = studio.dialog('Установить значение генератора G_ID?');
  await expect(dialog).toContainText('generator G_ID value 100;');
  expect(await studio.calls('RunScript')).toEqual([]);
  await dialog.getByRole('button', { name: 'Установить' }).click();
  await expect(dialog).toBeHidden();
  expect((await studio.calls('RunScript'))[0]?.args[2]).toBe('generator G_ID value 100;\n');
});

test.describe('a failed action', () => {
  test('keeps its dialog and tells why', async ({ studio }) => {
    const { page } = studio;
    await studio.open({ failedAlter: { steps: false } });
    await studio.connect('Склад');
    await page.locator('.tree-group', { hasText: 'Индексы' }).click();
    await studio.tree('IX_NAME').click({ button: 'right' });
    await page.getByRole('menuitem', { name: 'Отключить…' }).click();
    const dialog = studio.dialog('Отключить индекс IX_NAME?');
    await dialog.getByRole('button', { name: 'Отключить' }).click();
    await expect(dialog.getByRole('alert')).toHaveText('NULLs present');
    await dialog.getByRole('button', { name: 'Отмена' }).click();
    await expect(dialog).toBeHidden();
  });
});

test('an exception with an edited text asks before it closes', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Исключения' }).click();
  await studio.tree('E_STOP').dblclick();
  await page.getByLabel('Текст исключения').fill('Хватит');
  await studio.button('Изменить…').click();
  const dialog = studio.dialog('Изменить текст исключения E_STOP?');
  await expect(dialog).toContainText('exception E_STOP message Хватит;');
  await dialog.getByRole('button', { name: 'Отмена' }).click();
  await studio.tab('E_STOP').getByTitle('Закрыть').click();
  await expect(page.getByText('Новый текст исключения не применён')).toBeVisible();
});

test('privileges are given and taken', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await studio.tree('GOODS').dblclick();
  await studio.section('Права').click();
  await studio.button('Выдать…').click();
  const form = studio.dialog('Выдать права на GOODS');
  const show = form.getByRole('button', { name: 'Показать SQL…' });
  await form.getByLabel('Имя').fill('ivan');
  await expect(show).toBeDisabled();
  await form.getByLabel('SELECT').check();
  await show.click();
  await expect(studio.dialog('Выдать права на GOODS?')).toContainText('GRANT;');
  expect((await studio.calls('PlanGrant'))[0]?.args.slice(1)).toEqual([
    'table',
    'GOODS',
    { kind: 'user', grantee: 'ivan', privileges: ['SELECT'], option: false },
  ]);
  await page.keyboard.press('Enter'); // the focus is on «Отмена»
  await expect(studio.dialog('Выдать права на GOODS?')).toBeHidden();

  await studio.button('Отозвать…').click();
  await expect(studio.dialog('Отозвать права на GOODS?')).toContainText('REVOKE;');
  expect((await studio.calls('PlanRevoke'))[0]?.args.slice(3)).toEqual(['role', 'R_READ', false]);
});

test('a new exception starts as a statement', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Исключения' }).click({ button: 'right' });
  await page.getByRole('menuitem', { name: 'Создать исключение' }).click();
  await expect(page.locator('.monaco-editor:visible').first()).toContainText('CREATE EXCEPTION');
  expect(await studio.calls('Execute')).toEqual([]);
});
