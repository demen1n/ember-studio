import { expect, type Studio, test } from './studio';

// The system clipboard is one for all tests: catch what goes on it.
async function open(studio: Studio, options = {}) {
  await studio.page.addInitScript(() => {
    // eslint-disable-next-line @typescript-eslint/unbound-method -- called with this
    const set = DataTransfer.prototype.setData;
    DataTransfer.prototype.setData = function (type: string, data: string) {
      (type === 'text/html' ? (window.e2e.html ??= []) : window.e2e.clipboard).push(data);
      set.call(this, type, data);
    };
  });
  await studio.open(options);
  await studio.connect('Склад');
}

const texts = (s: Studio) => s.page.evaluate(() => window.e2e.clipboard);
const last = (s: Studio) => async () => (await texts(s)).at(-1);
const item = (s: Studio, name: string) => s.page.getByRole('menuitem', { name, exact: true });

test('cells chosen with the mouse are copied as a table', async ({ studio }) => {
  await open(studio);
  await studio.run('select * from goods');

  await studio.cell(0, 1).hover();
  await studio.page.mouse.down();
  await studio.cell(1, 2).hover();
  await studio.page.mouse.up();
  await expect(studio.page.locator('.cell-chosen')).toHaveCount(4);
  await studio.page.keyboard.press('Control+KeyC');

  await expect.poll(last(studio)).toBe('Болт М6\t10,00\r\nГайка М6\t4,50');
  await expect(studio.page.getByText('Скопировано строк: 2, столбцов: 2')).toBeVisible();
  const html = await studio.page.evaluate(() => window.e2e.html?.at(-1));
  expect(html).toContain('<td>10,00</td>');
});

test('Shift+arrows choose, Ctrl+Shift+C adds names of columns', async ({ studio }) => {
  await open(studio);
  await studio.run('select * from goods');
  await studio.cell(0, 0).click();
  await studio.page.keyboard.press('Shift+ArrowDown');
  await studio.page.keyboard.press('Shift+ArrowRight');
  await studio.page.keyboard.press('Control+Shift+KeyC');

  await expect.poll(last(studio)).toBe('ID\tNAME\r\n1\tБолт М6\r\n2\tГайка М6');

  // Another cell: one value, as it is.
  await studio.page.keyboard.press('ArrowDown');
  await expect(studio.page.locator('.cell-chosen')).toHaveCount(0);
  await studio.cell(1, 2).click();
  await studio.page.keyboard.press('Control+KeyC');
  await expect.poll(last(studio)).toBe('4.50');
});

test('the menu copies all, reading the rest first', async ({ studio }) => {
  await open(studio, { moreRows: true });
  await studio.run('select * from goods');

  await studio.cell(1, 1).click({ button: 'right' });
  await item(studio, 'Копировать всё с заголовками').click();

  await expect
    .poll(last(studio))
    .toBe(
      'ID\tNAME\tPRICE\r\n1\tБолт М6\t10,00\r\n2\tГайка М6\t4,50\r\n3\tШайба\t1,20\r\n4\t00123\t12,05',
    );
});

test('a part of a result is not copied as all of it', async ({ studio }) => {
  await open(studio, { moreRows: true, failures: { Fetch: 9 } });
  await studio.run('select * from goods');

  await studio.cell(1, 1).click({ button: 'right' });
  await item(studio, 'Копировать всё').click();
  await expect(
    studio.page.getByText('Не скопировано: результат прочитан не до конца'),
  ).toBeVisible();
  expect(await texts(studio)).toEqual([]);

  await studio.cell(1, 1).click({ button: 'right' });
  await studio.page.getByRole('menuitem', { name: /^Копировать прочитанное/ }).click();
  await expect.poll(last(studio)).toMatch(/^ID\tNAME\tPRICE\r\n1\t.*\r\n2\t.*\r\n3\t[^\r]*$/);
});

test('the menu of a header copies a column', async ({ studio }) => {
  await open(studio);
  await studio.run('select * from goods');
  const header = studio.page.locator('.ag-header-cell[col-id="1"]');

  await header.click({ button: 'right' });
  await item(studio, 'Копировать столбец').click();
  await expect.poll(last(studio)).toBe('Болт М6\r\nГайка М6\r\nШайба');

  await header.click({ button: 'right' });
  await item(studio, 'Копировать имя столбца').click();
  await expect.poll(last(studio)).toBe('NAME');
});

test('table data: the menu copies and marks rows, the first column too', async ({ studio }) => {
  await open(studio);
  await studio.tree('GOODS').dblclick();
  await studio.section('Данные').click();
  await expect(studio.cell(0, 2)).toHaveText('10.00');

  await studio.cell(2, 0).click({ button: 'right' });
  await item(studio, 'Копировать строки целиком').click();
  await expect.poll(last(studio)).toBe('3\tШайба\t1,20');

  await studio.cell(0, 1).click();
  await studio.cell(1, 1).click({ modifiers: ['Shift'] });
  await studio.cell(1, 1).click({ button: 'right' });
  await item(studio, 'Удалить строки (повторно — вернуть)').click();
  await expect(studio.button('Сохранить (2)')).toBeVisible();
});

test('Shift+click chooses from the focused cell, the menu keeps the choice', async ({ studio }) => {
  await open(studio);
  await studio.run('select * from goods');
  await studio.cell(0, 0).click();
  await studio.cell(1, 2).click({ modifiers: ['Shift'] });
  await expect(studio.page.locator('.cell-chosen')).toHaveCount(6);

  await studio.cell(1, 1).click({ button: 'right' });
  await expect(studio.page.locator('.cell-chosen')).toHaveCount(6);
  await studio.page.getByRole('menuitem', { name: /^Копировать\s*Ctrl\+C$/ }).click();
  await expect.poll(last(studio)).toBe('1\tБолт М6\t10,00\r\n2\tГайка М6\t4,50');
});
