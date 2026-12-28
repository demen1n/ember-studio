import { expect, test } from './studio';

test('a view is edited as text: the difference is shown before a compile', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Представления' }).click();
  await studio.tree('V_GOODS').dblclick();
  await expect(page.locator('.monaco-editor:visible').first()).toContainText(
    'CREATE OR ALTER VIEW V_GOODS',
  );

  await studio.section('Поля').click();
  await expect(page.getByText('Товары в наличии')).toBeVisible();
  await expect(page.getByRole('gridcell', { name: 'PRICE' })).toBeVisible();

  await studio.section('Представление').click();
  await studio.typeSql('CREATE OR ALTER VIEW V_GOODS (ID) AS select 1');
  await page.keyboard.press('Control+F9');
  const dialog = studio.dialog('Компилировать?');
  await expect(dialog).toContainText('IBE$VERSION_HISTORY');
  expect(await studio.calls('CompileRoutine')).toEqual([]);
  await dialog.getByRole('button', { name: 'Компилировать' }).click();
  await expect(page.getByText('Скомпилировано')).toBeVisible();
});

test('a new view starts from a template', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Представления' }).click({ button: 'right' });
  await page.getByRole('menuitem', { name: 'Создать представление' }).click();
  await expect(page.locator('.monaco-editor:visible').first()).toContainText(
    'CREATE OR ALTER VIEW',
  );
  expect((await studio.calls('NewRoutine'))[0]?.args).toEqual(['view']);
  await studio.section('Поля').click();
  await expect(page.getByText('Объект ещё не создан')).toBeVisible();
});

test('a name in use asks before the object is replaced', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Представления' }).click({ button: 'right' });
  await page.getByRole('menuitem', { name: 'Создать представление' }).click();
  await studio.typeSql('CREATE OR ALTER VIEW V_GOODS (ID) AS select 1');
  await page.keyboard.press('Control+F9');

  const dialog = studio.dialog('Заменить существующий объект?');
  await expect(dialog).toContainText('в базе уже есть представление V_GOODS');
  await expect(dialog).toContainText('select ID'); // the text that would be lost
  await page.keyboard.press('Escape');
  await expect(dialog).toHaveCount(0);
  expect(await studio.calls('CompileRoutine')).toEqual([]);

  await page.keyboard.press('Control+F9');
  await dialog.getByRole('button', { name: 'Заменить' }).click();
  await expect(page.getByText('Скомпилировано')).toBeVisible();
  expect(await studio.calls('CompileRoutine')).toHaveLength(1);
});

test('a new view with a free name compiles at once', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Представления' }).click({ button: 'right' });
  await page.getByRole('menuitem', { name: 'Создать представление' }).click();
  await studio.typeSql('CREATE OR ALTER VIEW V_FREE (ID) AS select 1');
  await page.keyboard.press('Control+F9');
  await expect(page.getByText('Скомпилировано')).toBeVisible();
});
