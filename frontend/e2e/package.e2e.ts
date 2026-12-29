import { expect, type Studio, test } from './studio';

// F_PRICE is far below the start of the body.
async function expectAtFunction(studio: Studio) {
  await expect(studio.section('Тело')).toHaveAttribute('aria-selected', 'true');
  const line = studio.page.locator('.view-line:visible', { hasText: 'FUNCTION F_PRICE' });
  await expect(line).toBeInViewport();
  // The name is selected and the editor has the focus.
  await studio.page.keyboard.type('F_NEW');
  await expect(
    studio.page.locator('.view-line:visible', { hasText: 'FUNCTION F_NEW RETURNS' }),
  ).toBeVisible();
}

test('Ctrl+click on a routine of a package opens its definition', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.typeSql('select PK.F_PRICE');
  const name = studio.page.locator('.view-line span', { hasText: 'F_PRICE' }).last();
  await name.click({ modifiers: ['Control'] });
  await expectAtFunction(studio);
});

test('a routine of a package opens from the tree, again too', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.page.locator('.tree-group', { hasText: 'Пакеты' }).click();
  await studio.tree('PK').click();
  const leaf = studio.page.locator('.tree-leaf', { hasText: 'F_PRICE' });
  await leaf.dblclick();
  await expect(studio.section('Тело')).toHaveAttribute('aria-selected', 'true');
  await studio.section('Заголовок').click();
  await leaf.dblclick();
  await expectAtFunction(studio);
});

test('a routine of a package opens by Ctrl+P', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.page.keyboard.press('Control+KeyP');
  await studio.page.keyboard.type('F_PRICE');
  await studio.page.keyboard.press('Enter');
  await expectAtFunction(studio);
});

// The focus went to the body while it was still hidden, and was lost.
test('the definition has the focus on a slow machine too', async ({ studio }) => {
  await studio.open();
  const cdp = await studio.page.context().newCDPSession(studio.page);
  await cdp.send('Emulation.setCPUThrottlingRate', { rate: 8 });
  await studio.connect('Склад');
  await studio.page.locator('.tree-group', { hasText: 'Пакеты' }).click();
  await studio.tree('PK').click();
  await studio.page.locator('.tree-leaf', { hasText: 'F_PRICE' }).dblclick();
  await expectAtFunction(studio);
});
