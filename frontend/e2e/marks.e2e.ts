import { expect, type Studio, test } from './studio';

// Colours of a domain and of a built-in type: they have to be the same.
const colours = (studio: Studio, word: string) =>
  studio.page.evaluate((type) => {
    const shown = [...document.querySelectorAll('.view-line span span')].filter(
      (e) => e.getClientRects().length > 0,
    );
    const colour = (text: string) => {
      const el = shown.find((e) => e.textContent === text);
      return el ? getComputedStyle(el).color : `no ${text}`;
    };
    return [colour('DOM$PRICE'), colour(type)];
  }, word);

const domains = (studio: Studio) => studio.page.locator('.sql-domain:visible');

test('a domain has the colour of a type', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.typeSql('execute block (a DOM$PRICE = ?, b INTEGER = ?) as begin end');
  await expect(domains(studio)).toHaveText('DOM$PRICE');
  const [domain, type] = await colours(studio, 'INTEGER');
  expect(domain).toBe(type);
});

test('texts that are only shown are marked too', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await studio.tree('GOODS').dblclick();
  await studio.section('DDL').click();
  await expect(domains(studio)).toHaveText('DOM$PRICE');

  await page.locator('.tree-group', { hasText: 'Представления' }).click();
  await studio.tree('V_GOODS').dblclick();
  await studio.typeSql('CREATE OR ALTER VIEW V_GOODS (ID) AS select cast(1 as DOM$PRICE)');
  await page.keyboard.press('Control+F9');
  const dialog = studio.dialog('Компилировать?');
  await expect(dialog.locator('.modified .sql-domain')).toHaveText('DOM$PRICE');
});

// React stops an editor when 50 keys in a row leave it work for later.
test('fast typing does not break the editors', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  const text = `select ${'a '.repeat(150)}`;
  await studio.typeSql(text);
  await studio.page.keyboard.press('F9');
  await expect.poll(async () => (await studio.calls('PlanRun')).at(-1)?.args[0]).toBe(text);

  await studio.page.locator('.tree-group', { hasText: 'Представления' }).click();
  await studio.tree('V_GOODS').dblclick();
  await studio.typeSql(`CREATE OR ALTER VIEW V_GOODS AS ${text}`);
  await expect(studio.page.locator('.monaco-editor:visible').first()).toContainText('a a a a');
});
