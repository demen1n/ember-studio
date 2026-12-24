import { expect, type Studio, test } from './studio';

const lost = 'Соединение с сервером потеряно';

async function openGoods(studio: Studio, failures: Record<string, number>) {
  await studio.open({ failures });
  await studio.connect('Склад');
  await studio.tree('GOODS').dblclick();
}

// What brings a panel back after a failed read.
const ways: [string, (studio: Studio) => Promise<void>][] = [
  ['the button', (s) => s.button('Повторить').click()],
  ['a metadata refresh', (s) => s.page.getByTitle('Обновить метаданные').click()],
  ['the server back', (s) => s.emit('conn:state', { connId: 'c-dev', online: true })],
];

for (const [name, bringBack] of ways) {
  test(`where a column is used is read again: ${name}`, async ({ studio }) => {
    await openGoods(studio, { Dependencies: 1 });
    const uses = studio.page.locator('.te-uses');
    await expect(uses).toContainText(lost);
    await bringBack(studio);
    await expect(uses.getByRole('button', { name: 'P_RECALC' })).toBeVisible();
    await expect(uses).not.toContainText(lost);
    expect(await studio.calls('Dependencies')).toHaveLength(2);
  });
}

test.describe('sections of a table are read again', () => {
  for (const [section, method, shown] of [
    ['Зависимости', 'Dependencies', 'P_RECALC'],
    ['Права', 'Grants', 'R_READ'],
    ['DDL', 'ObjectDDL', 'CREATE TABLE GOODS'],
  ] as const) {
    test(section, async ({ studio }) => {
      // The columns show dependencies too, and fail first.
      await openGoods(studio, { [method]: method === 'Dependencies' ? 2 : 1 });
      if (method === 'Dependencies') await expect(studio.page.getByText(lost)).toBeVisible();
      await studio.section(section).click();
      await expect(studio.page.getByText(lost)).toBeVisible();
      await studio.button('Повторить').click();
      await expect(studio.page.locator('.table-editor')).toContainText(shown);
      await expect(studio.page.getByText(lost)).toBeHidden();
    });
  }
});

test('a table that did not open is opened again', async ({ studio }) => {
  await openGoods(studio, { OpenTable: 1 });
  await expect(studio.page.getByText(lost)).toBeVisible();
  await studio.button('Повторить').click();
  await expect(studio.section('Поля')).toBeVisible();
});

test('a hidden tab reads again only when it is shown', async ({ studio }) => {
  await openGoods(studio, {});
  await expect(studio.page.locator('.te-uses')).toContainText('P_RECALC');
  await studio.tree('STOCK').dblclick();
  await expect.poll(async () => (await studio.calls('Dependencies')).length).toBe(2);

  const refreshed = () => studio.calls('Dependencies').then((c) => c.map((x) => x.args[2]));
  await studio.page.getByTitle('Обновить метаданные').click();
  await expect.poll(refreshed).toEqual(['GOODS', 'STOCK', 'STOCK']);
  await studio.tab('GOODS').click();
  await expect.poll(refreshed).toEqual(['GOODS', 'STOCK', 'STOCK', 'GOODS']);
});
