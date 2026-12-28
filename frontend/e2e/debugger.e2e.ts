import { expect, test } from './studio';

test('a procedure goes step by step, stops at a breakpoint and is rolled back', async ({
  studio,
}) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Процедуры' }).click();
  await studio.tree('P_RECALC').click({ button: 'right' });
  await page.getByRole('menuitem', { name: 'Отладить' }).click();

  const view = page.locator('.debugger-view');
  await expect(view).toContainText('Генераторы не возвращаются');
  await view.getByRole('button', { name: 'Начать отладку' }).click();
  const dialog = studio.dialog('Параметры');
  await dialog.getByLabel(':ID').fill('7');
  await page.keyboard.press('Enter');

  const vars = view.getByRole('table', { name: 'Переменные' });
  await expect(vars.locator('tbody tr').nth(1)).toContainText('NULL');
  await expect(view.locator('.debug-at')).toHaveCount(1);
  await page.keyboard.press('F8');
  await expect(vars.locator('tr.changed')).toContainText('7');

  // The margin beside line 6; the click sets a breakpoint there.
  const row = view.locator('.view-line').nth(5);
  const box = await row.boundingBox();
  const editor = await view.locator('.monaco-editor').boundingBox();
  await page.mouse.click((editor?.x ?? 0) + 8, (box?.y ?? 0) + (box?.height ?? 0) / 2);
  await expect(view.locator('.debug-break')).toHaveCount(1);
  await page.keyboard.press('F9');
  await expect(vars.locator('tr.changed')).toContainText('8');
  const runs = await studio.calls('DebugRun');
  expect(runs.map((c) => c.args[2])).toEqual([
    { mode: 'step', breakpoints: [], lasting: false },
    { mode: 'continue', breakpoints: [{ unit: '', line: 6 }], lasting: false },
  ]);

  await page.keyboard.press('F9');
  await expect(view.getByRole('status')).toContainText('Выполнено до конца');
  await expect(view.getByRole('table', { name: 'Строки SUSPEND' })).toContainText('8');
  await view.getByRole('button', { name: 'Rollback' }).click();
  await expect(view.getByRole('status')).toContainText('откачена');
  expect((await studio.calls('DebugEnd')).map((c) => c.args[2])).toEqual([false]);
  expect((await studio.calls('DebugStart'))[0]?.args[3]).toEqual({ ID: '7' });
});

test('a commit asks first; closing the tab rolls back', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Процедуры' }).click();
  await studio.tree('P_RECALC').dblclick();
  await studio.button('Отладить').click();
  const view = page.locator('.debugger-view');
  const finish = async () => {
    await page.keyboard.press('F9');
    await studio.dialog('Параметры').getByRole('button', { name: 'Начать' }).click();
    await expect(view.locator('.debug-at')).toHaveCount(1);
    await page.keyboard.press('F9');
    await expect(view.getByRole('status')).toContainText('до конца');
  };
  await expect(view.getByRole('button', { name: 'Начать отладку' })).toBeVisible();
  await view.locator('.debug-limits').click();
  await finish();
  await view.getByRole('button', { name: 'Commit…' }).click();
  const dialog = studio.dialog('Сохранить изменения отладки?');
  await dialog.getByRole('button', { name: 'Отмена' }).click();
  expect(await studio.calls('DebugEnd')).toEqual([]);
  await view.getByRole('button', { name: 'Commit…' }).click();
  await dialog.getByRole('button', { name: 'Commit' }).click();
  await expect(view.getByRole('status')).toContainText('сохранены');

  await view.locator('.debug-limits').click();
  await finish();
  await page.locator('.doc-group.active').getByTitle('Закрыть').click();
  await expect(view).toHaveCount(0);
  expect((await studio.calls('DebugEnd')).map((c) => c.args[2])).toEqual([true, false]);
});

test('an EXECUTE BLOCK of the editor is debugged as a copy', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  const debug = page.locator('.sql-toolbar').getByRole('button', { name: 'Отладить' });
  await studio.typeSql('select 1 from t');
  await debug.click();
  await expect(page.getByText('отлаживается только EXECUTE BLOCK')).toBeVisible();
  expect(await studio.calls('DebugOpen')).toEqual([]);

  const block = 'execute block (ID integer = :ID) as begin end';
  await studio.typeSql(block);
  await debug.click();
  const view = page.locator('.debugger-view');
  await expect(view).toContainText('Это копия текста');
  await expect(page.locator('.doc-group.active')).toContainText('Отладка: EXECUTE BLOCK');
  await view.getByRole('button', { name: 'Начать отладку' }).click();
  await studio.dialog('Параметры').getByRole('button', { name: 'Начать' }).click();
  await expect(view.locator('.debug-at')).toHaveCount(1);
  const target = { kind: '', package: '', name: '', block };
  expect((await studio.calls('DebugOpen'))[0]?.args[1]).toEqual(target);
  expect((await studio.calls('DebugStart'))[0]?.args[2]).toEqual(target);
});

test('the debugger goes into a call and back, the stack shows the caller', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Процедуры' }).click();
  await studio.tree('P_RECALC').click({ button: 'right' });
  await page.getByRole('menuitem', { name: 'Отладить' }).click();
  const view = page.locator('.debugger-view');
  await view.getByRole('button', { name: 'Начать отладку' }).click();
  await studio.dialog('Параметры').getByRole('button', { name: 'Начать' }).click();
  await expect(view.locator('.debug-at')).toHaveCount(1);
  const stack = view.getByRole('list', { name: 'Стек вызовов' });
  await expect(stack).toHaveCount(0);

  await page.keyboard.press('F7');
  await expect(stack.getByRole('button')).toHaveText(['PK.F строка 3', 'P_RECALC строка 4']);
  await expect(view.locator('.monaco-editor')).toContainText('PACKAGE BODY');
  await expect(view.locator('.debug-at')).toHaveCount(1);
  await expect(view.locator('.view-line', { hasText: '41' })).toBeInViewport();
  const vars = view.getByRole('table', { name: 'Переменные' });
  await expect(vars).toContainText('77');
  await page.keyboard.press('F5'); // a breakpoint in the package
  await expect(view.locator('.debug-break')).toHaveCount(1);

  await stack.getByRole('button', { name: 'P_RECALC' }).click();
  await expect(view.locator('.monaco-editor')).toContainText('PROCEDURE');
  await expect(view.locator('.debug-break')).toHaveCount(0);
  await expect(vars).toContainText('ID');

  await stack.getByRole('button', { name: 'PK.F' }).click();
  await expect(view.locator('.debug-break')).toHaveCount(1);
  await page.keyboard.press('Shift+F8');
  await expect(view.getByRole('status')).toContainText('PK.F вернула 41');
  await expect(stack).toHaveCount(0);
  expect((await studio.calls('DebugRun')).map((c) => c.args[2])).toEqual([
    { mode: 'into', breakpoints: [], lasting: false },
    { mode: 'out', breakpoints: [{ unit: 'PACKAGE BODY PK', line: 3 }], lasting: false },
  ]);
});

test('a private function of a package is debugged from the tree', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Пакеты' }).click();
  await studio.tree('PK').click();
  await page.locator('.tree-leaf', { hasText: 'F_PRICE' }).click({ button: 'right' });
  await page.getByRole('menuitem', { name: 'Отладить' }).click();
  await expect(page.locator('.doc-group.active')).toContainText('Отладка: PK.F_PRICE');
  const view = page.locator('.debugger-view');
  await expect(view).toContainText('Функция действительно меняет данные');
  await view.getByRole('button', { name: 'Начать отладку' }).click();
  await studio.dialog('Параметры').getByRole('button', { name: 'Начать' }).click();
  await expect(view.locator('.debug-at')).toHaveCount(1);
  await page.keyboard.press('F9');
  await expect(view.getByRole('table', { name: 'Результат функции' })).toContainText('6');
  const target = { kind: 'function', package: 'PK', name: 'F_PRICE', block: '' };
  expect((await studio.calls('DebugOpen'))[0]?.args[1]).toEqual(target);
  expect((await studio.calls('DebugStart'))[0]?.args[2]).toEqual(target);
});
