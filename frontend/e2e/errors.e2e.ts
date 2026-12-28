import { expect, test } from './studio';

test('an error can be copied and leads to its line', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await studio.run('wrong text');
  const error = page.locator('.sql-error:visible');
  await expect(error).toContainText('Token unknown: WRONG');
  await error.getByRole('button', { name: 'Копировать' }).click();
  expect((await page.evaluate(() => window.e2e.clipboard)).at(-1)).toMatch(
    /^SQLCODE -104 .*\nToken unknown: WRONG$/,
  );
  await error.getByRole('button', { name: 'К строке' }).click();
  await page.keyboard.type('X');
  await expect(page.locator('.monaco-editor:visible .view-lines').first()).toContainText(/Xwrong/);
});

test('a call that failed does not leave the old result', async ({ studio }) => {
  const { page } = studio;
  await studio.open({ failures: { Execute: 1 } });
  await studio.connect('Склад');
  await studio.run('select 1 from goods');
  await expect(page.locator('.sql-error:visible')).toContainText('Не выполнено');
  await studio.run('select 2 from goods');
  await expect(page.locator('.sql-error:visible')).toHaveCount(0);
});

test('a long query shows its time and that it is being stopped', async ({ studio }) => {
  const { page } = studio;
  await studio.open({ delays: { Execute: 3500 } });
  await studio.connect('Склад');
  await studio.run('select 1 from goods');
  await expect(page.getByText(/^Выполняется… [1-9] с$/)).toBeVisible();
  await page.getByRole('button', { name: 'Прервать' }).click();
  await expect(page.getByText(/^Отменяется…/)).toBeVisible();
  await expect(page.getByText(/^Отменяется…/)).toBeHidden();
});

test('connecting can be stopped', async ({ studio }) => {
  const { page } = studio;
  await studio.open({ delays: { Connect: 2000 } });
  await page.getByText('Склад', { exact: true }).dblclick();
  await page.locator('.app-status').getByRole('button', { name: 'Отменить' }).click();
  expect(await studio.calls('CancelConnect')).toHaveLength(1);
});

test('the menu of the editor is in Russian and runs the statement', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await studio.typeSql('select 1 from goods');
  const lines = page.locator('.monaco-editor:visible .view-lines').first();
  await lines.click({ button: 'right' });
  await expect(page.getByRole('menuitem', { name: 'План' })).toBeVisible();
  await expect(page.getByRole('menuitem', { name: 'Вырезать' })).toBeVisible();
  // Monaco takes no clicks in the first moments of a menu: open it again then.
  await expect(async () => {
    await lines.click({ button: 'right' });
    const item = page.getByRole('menuitem', { name: 'Выполнить оператор' });
    await item.hover({ timeout: 1000 });
    await page.waitForTimeout(300);
    await item.click({ timeout: 1000 });
    // The run starts a moment after the click: do not click again before that.
    await expect
      .poll(async () => (await studio.calls('PlanRun')).length, { timeout: 3000 })
      .toBeGreaterThan(0);
  }).toPass();
  await page.waitForTimeout(300);
  expect(await studio.calls('PlanRun')).toHaveLength(1);
});

test('tabs close from their menu and by keys', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await studio.typeSql('select 1');
  await studio.tree('GOODS').dblclick();
  await expect(studio.tab('GOODS')).toHaveAttribute('aria-selected', 'true');
  await page.keyboard.press('Control+Tab');
  await expect(studio.tab('SQL').first()).toHaveAttribute('aria-selected', 'true');
  await page.keyboard.press('Control+Tab');
  await expect(studio.tab('GOODS')).toHaveAttribute('aria-selected', 'true');
  await page.keyboard.press('Control+KeyW');
  await expect(studio.tab('GOODS')).toHaveCount(0);

  await studio.tree('GOODS').dblclick();
  await studio.tab('GOODS').click({ button: 'right' });
  await page.getByRole('menuitem', { name: 'Закрыть другие' }).click();
  await expect(page.locator('.doc-tab')).toHaveCount(1);
  await expect(studio.tab('GOODS')).toBeVisible();
  await studio.tab('GOODS').click({ button: 'right' });
  await page.getByRole('menuitem', { name: 'Закрыть все' }).click();
  await expect(page.locator('.doc-tab')).toHaveCount(0);
});
