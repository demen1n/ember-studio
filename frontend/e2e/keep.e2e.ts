import { expect, test } from './studio';

test('a closed query and a closed tab come back', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await studio.typeSql('select 1');
  await page.keyboard.press('Control+KeyT');
  await expect(studio.tab('Запрос 2')).toHaveAttribute('aria-selected', 'true');
  await studio.typeSql('select 2');
  await page.keyboard.press('Control+KeyW');
  await expect(studio.tab('Запрос 2')).toHaveCount(0);
  await page.keyboard.press('Control+Shift+KeyT');
  await expect(studio.tab('Запрос 2')).toHaveAttribute('aria-selected', 'true');
  const lines = page.locator('.monaco-editor:visible .view-lines').first();
  await expect(lines).toContainText(/select\s2/);

  await studio.tree('GOODS').dblclick();
  const group = page.locator('.doc-group.active');
  await expect(group).toContainText('GOODS');
  await group.getByTitle('Закрыть').click();
  await expect(studio.tab('GOODS')).toHaveCount(0);
  await page.keyboard.press('Control+Shift+KeyT');
  await expect(studio.tab('GOODS')).toHaveAttribute('aria-selected', 'true');
});

test('the edits of a view outlive a restart', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Представления' }).click();
  await studio.tree('V_GOODS').dblclick();
  await studio.typeSql('create view mine');
  await expect(page.locator('.doc-group.active .doc-mark.edits')).toBeVisible();
  await expect
    .poll(async () => JSON.stringify((await studio.calls('SaveDrafts')).at(-1)?.args ?? []))
    .toContain('create view mine');

  await page.reload();
  await studio.connect('Склад');
  await expect(page.locator('.monaco-editor:visible').first()).toContainText(/create\sview\smine/);
  await expect(page.getByText('ещё не скомпилированные')).toBeVisible();
  await expect(page.locator('.doc-group.active .doc-mark.edits')).toBeVisible();
});

test('what is typed during a compile stays', async ({ studio }) => {
  const { page } = studio;
  await studio.open({ delays: { CompileRoutine: 1500 } });
  await studio.connect('Склад');
  await page.locator('.tree-group', { hasText: 'Представления' }).click();
  await studio.tree('V_GOODS').dblclick();
  await studio.typeSql('create view a');
  await page.keyboard.press('Control+F9');
  await studio.dialog('Компилировать?').getByRole('button', { name: 'Компилировать' }).click();
  await studio.typeSql('create view later');
  await expect(page.getByText('Набранное за это время осталось')).toBeVisible();
  await expect(page.locator('.monaco-editor:visible').first()).toContainText(/view\slater/);
});
