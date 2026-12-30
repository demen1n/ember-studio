import { expect, type Studio, test } from './studio';

const list = (studio: Studio) => studio.page.getByRole('dialog', { name: 'Открытые вкладки' });
const rows = (studio: Studio) => studio.page.locator('.palette').getByRole('option');

async function openSome(studio: Studio) {
  await studio.open();
  await studio.connect('Склад');
  await studio.typeSql('select 42 from dual');
  for (const name of ['GOODS', 'STOCK']) {
    await studio.tree(name).dblclick();
    await expect(studio.tab(name)).toHaveAttribute('aria-selected', 'true');
  }
}

test('Ctrl+E lists the open tabs, the one before is a key away', async ({ studio }) => {
  const { page } = studio;
  await openSome(studio);
  await page.keyboard.press('Control+KeyE');
  await expect(rows(studio)).toContainText(['STOCK', 'GOODS', 'Запрос 1']);
  await page.keyboard.press('Enter');
  await expect(list(studio)).toBeHidden();
  await expect(studio.tab('GOODS')).toHaveAttribute('aria-selected', 'true');

  // From an editor too, and a query is found by its text.
  await page.keyboard.press('Control+KeyE');
  await page.keyboard.type('42 from');
  await expect(rows(studio)).toHaveCount(1);
  await page.keyboard.press('Enter');
  const text = page.locator('.monaco-editor:visible .view-lines').first();
  await expect(text).toContainText(/select\s42/);
  await page.locator('.monaco-editor:visible').first().click();
  await page.keyboard.press('Control+KeyE');
  await expect(list(studio)).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(list(studio)).toBeHidden();
});

test('every query of an editor has a line and opens by it', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await studio.typeSql('select 1');
  await page.keyboard.press('Control+KeyT');
  await expect(studio.tab('Запрос 2')).toHaveAttribute('aria-selected', 'true');
  await studio.tree('GOODS').dblclick();
  await expect(studio.tab('GOODS')).toHaveAttribute('aria-selected', 'true');
  await studio.button('3').click();
  await expect(rows(studio)).toHaveCount(3);
  await rows(studio).filter({ hasText: 'select 1' }).click();
  await expect(studio.tab('Запрос 1')).toHaveAttribute('aria-selected', 'true');
});

test('the list closes tabs and asks about lost work', async ({ studio }) => {
  const { page } = studio;
  await openSome(studio);
  await studio.tab('SQL').first().click();
  await studio.run('update goods set price = 1');
  await expect(page.getByRole('group', { name: 'Транзакция' })).toContainText('незакоммиченные');
  await page.keyboard.press('Control+KeyE');
  await rows(studio).filter({ hasText: 'STOCK' }).getByTitle('Закрыть вкладку').click();
  await expect(rows(studio)).toHaveCount(2);
  await expect(studio.tab('STOCK')).toHaveCount(0);

  const query = rows(studio).filter({ hasText: 'Запрос 1' });
  await expect(query.getByRole('img', { name: 'незакоммиченные изменения' })).toBeVisible();
  await query.getByTitle('Закрыть вкладку').click();
  await expect(list(studio)).toBeHidden();
  await expect(studio.dialog(/Закрыть «/)).toBeVisible();
});

test('the arrows are only where the strip hides tabs', async ({ studio }) => {
  const { page } = studio;
  await openSome(studio);
  const left = page.getByTitle('Вкладки слева');
  const right = page.getByTitle('Вкладки справа');
  await expect(left).toBeHidden();
  await expect(right).toBeHidden();

  await page.setViewportSize({ width: 560, height: 600 });
  for (let i = 0; i < 3; i++) await page.getByTitle('Новый SQL-редактор').click();
  await expect(left).toBeVisible();
  await expect(async () => {
    await right.click({ timeout: 500 });
    await expect(right).toBeHidden({ timeout: 500 });
  }).toPass();
  await expect(async () => {
    await left.click({ timeout: 500 });
    await expect(left).toBeHidden({ timeout: 500 });
  }).toPass();
  await expect(right).toBeVisible();
  await expect(studio.tab('SQL').first()).toBeInViewport();
});

test('Ctrl+P has the open tabs first', async ({ studio }) => {
  const { page } = studio;
  await openSome(studio);
  await page.keyboard.press('Control+KeyP');
  await expect(rows(studio).nth(0)).toContainText(/GOODS.*открыта/);
  await expect(rows(studio).nth(1)).toContainText(/Запрос 1.*открыта/);
  await page.keyboard.type('goods');
  await expect(rows(studio).filter({ hasText: /^GOODS/ })).toHaveCount(1);
  await page.keyboard.press('Enter');
  await expect(studio.tab('GOODS')).toHaveCount(1);
  await expect(studio.tab('GOODS')).toHaveAttribute('aria-selected', 'true');
});
