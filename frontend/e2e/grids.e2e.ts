import { expect, type Studio, test } from './studio';

const many = Array.from({ length: 900 }, (_, i) => [
  String(i + 4),
  `Товар ${String(i + 4)}`,
  '1.00',
]);

async function openData(studio: Studio) {
  await studio.connect('Склад');
  await studio.tree('GOODS').dblclick();
  await studio.section('Данные').click();
  await expect(studio.cell(0, 2)).toBeVisible();
}

const scrollTo = (studio: Studio, top: number) =>
  studio.page.evaluate((y) => {
    const all = [...document.querySelectorAll('.ag-grid-viewport')];
    const shown = all.find((e) => e.getClientRects().length > 0);
    if (shown) shown.scrollTop = y;
  }, top);

test('a header orders the result, a third click gives the order back', async ({ studio }) => {
  await studio.open({ moreRows: true });
  await studio.connect('Склад');
  await studio.run('select * from goods');
  const header = studio.page.locator('.ag-header-cell[col-id="2"]:visible');
  await header.click();
  await expect(studio.cell(0, 2)).toHaveText('1.20');
  await expect(studio.cell(3, 2)).toHaveText('12.05'); // was not read before
  await header.click();
  await expect(studio.cell(0, 2)).toHaveText('12.05');
  await header.click();
  await expect(studio.cell(0, 2)).toHaveText('10.00');
});

test('scrolling reads on, a save keeps the place', async ({ studio }) => {
  await studio.open({ moreGoods: many, pageSize: 200 });
  await openData(studio);
  const footer = studio.page.locator('.data-grid .query-grid-footer');
  await expect(footer).toContainText('Строк: 200');
  await scrollTo(studio, 1_000_000);
  await expect(footer).toContainText('Строк: 400');
  await scrollTo(studio, 1_000_000);
  await expect(footer).toContainText('Строк: 600');

  const row = await studio.page.evaluate(() =>
    Number(
      [...document.querySelectorAll('.data-grid .ag-row')]
        .filter((e) => e.getClientRects().length > 0)
        .at(5)
        ?.getAttribute('row-index'),
    ),
  );
  expect(row).toBeGreaterThan(200);
  await studio.editCell(row, 2, '7.70');
  await studio.button('Сохранить (1)').click();
  await expect(studio.page.getByText('сохранено изменений: 1')).toBeVisible();
  await expect(studio.cell(row, 2)).toHaveText('7.70');
  await expect(footer).toContainText('Строк: 600');
});

test('a range is pasted, rows past the end are new', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await openData(studio);
  await page.evaluate(() => window.e2e.clipboard.push('Винт\t1 000,5\r\nГвоздь\t2'));
  await studio.cell(2, 1).click();
  await page.keyboard.press('Control+KeyV');
  await expect(studio.cell(2, 1)).toHaveText('Винт');
  await expect(studio.cell(3, 1)).toHaveText('Гвоздь');
  await studio.button('Сохранить (2)').click();
  await expect.poll(async () => (await studio.calls('SaveRows')).length).toBe(1);
  const [save] = await studio.calls('SaveRows');
  expect(save?.args[3]).toMatchObject([
    { op: 'update', values: [{ value: 'Винт' }, { column: 'PRICE', value: '1000.5' }] },
    { op: 'insert', values: [{ value: 'Гвоздь' }, { column: 'PRICE', value: '2' }] },
  ]);
});

test('a row is duplicated without its key', async ({ studio }) => {
  await studio.open();
  await openData(studio);
  await studio.cell(1, 1).click({ button: 'right' });
  await studio.page.getByRole('menuitem', { name: 'Дублировать строку' }).click();
  await expect(studio.cell(3, 1)).toHaveText('Гайка М6');
  await expect(studio.cell(3, 0)).toHaveText('');
});

test('the data tab is exported in its order', async ({ studio }) => {
  await studio.open();
  await openData(studio);
  await studio.page.locator('.data-grid').getByRole('button', { name: 'CSV' }).click();
  await expect(studio.page.getByText(/Экспорт… строк: 1\s500/)).toBeVisible();
  await studio.page.locator('.data-grid').getByRole('button', { name: 'Прервать' }).click();
  await expect(studio.page.getByText('Экспорт прерван, файл не записан')).toBeVisible();
  const [call] = await studio.calls('Export');
  expect(call?.args.slice(1, 3)).toEqual([
    expect.stringMatching(/-data-export$/),
    'SELECT ID, NAME, PRICE FROM GOODS',
  ]);
});

const picture = [['4', { blob: 'binary', size: 42 }, '1.00']];

test('a BLOB with a picture is shown', async ({ studio }) => {
  await studio.open({ moreGoods: picture });
  await studio.connect('Склад');
  await studio.run('select * from goods');
  await studio.button('[BLOB 42 Б]').click();
  await expect(studio.page.getByRole('img', { name: 'NAME, строка 4' })).toBeVisible();
  await expect(studio.button('Загрузить из файла…')).toHaveCount(0);
});

test('a file is put into a BLOB', async ({ studio }) => {
  await studio.open({ moreGoods: picture, binaryNames: true });
  await openData(studio);
  await studio.button('[BLOB 42 Б]').click();
  await studio.button('Загрузить из файла…').click();
  await expect(studio.cell(3, 1)).toHaveText('[файл logo.png, 2.0 КБ]');
  await studio.button('Сохранить (1)').click();
  await expect.poll(async () => (await studio.calls('SaveRows')).length).toBe(1);
  const [save] = await studio.calls('SaveRows');
  expect(save?.args[3]).toEqual([
    {
      op: 'update',
      key: [{ column: 'ID', value: '4' }],
      values: [],
      was: [],
      files: [{ column: 'NAME', token: 'f1' }],
    },
  ]);
});
