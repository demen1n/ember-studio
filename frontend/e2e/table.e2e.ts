import { expect, type Studio, test } from './studio';

const price = 2;

async function openData(studio: Studio, connection: string) {
  await studio.connect(connection);
  await studio.tree('GOODS').dblclick();
  await studio.section('Данные').click();
  await expect(studio.cell(0, price)).toHaveText('10.00');
}

test('a changed row is saved with the value it had', async ({ studio }) => {
  await studio.open();
  await openData(studio, 'Склад');
  await studio.editCell(0, price, '12.50');

  await studio.button('Сохранить (1)').click();

  await expect(studio.page.getByText('сохранено изменений: 1')).toBeVisible();
  await expect(studio.button('Сохранить')).toBeDisabled();
  await expect(studio.cell(0, price)).toHaveText('12.50');
  const [save] = await studio.calls('SaveRows');
  expect(save?.args.slice(2)).toEqual([
    'GOODS',
    [
      {
        op: 'update',
        key: [{ column: 'ID', value: '1' }],
        values: [{ column: 'PRICE', value: '12.50' }],
        was: [{ column: 'PRICE', value: '10.00' }],
      },
    ],
    true,
  ]);
});

test('PROD asks before saving', async ({ studio }) => {
  await studio.open();
  await openData(studio, 'Бухгалтерия');
  await studio.editCell(1, price, '5.00');

  await studio.page.keyboard.press('Control+Alt+KeyC');
  const question = studio.dialog('Сохранить изменения в PROD?');
  await expect(question).toBeVisible();
  await studio.page.keyboard.press('Escape');
  await expect(question).toBeHidden();
  expect(await studio.calls('SaveRows')).toHaveLength(0);

  await studio.page.keyboard.press('Control+Alt+KeyC');
  await studio.page.keyboard.press('Enter');
  await expect(studio.page.getByText('сохранено изменений: 1')).toBeVisible();
});

test('a row changed by somebody else is not overwritten silently', async ({ studio }) => {
  await studio.open({ changedByOthers: { '1': '11.00' } });
  await openData(studio, 'Склад');
  await studio.editCell(0, price, '12.50');
  await studio.button('Сохранить (1)').click();

  const conflict = studio.dialog('Строки уже изменил кто-то другой');
  await expect(conflict.getByRole('row').nth(1)).toHaveText(/PRICE\s*10\.00\s*11\.00\s*12\.50/);
  await conflict.getByRole('button', { name: 'Оставить моё' }).click();
  await expect(conflict).toBeHidden();

  await studio.button('Сохранить (1)').click();
  await expect(studio.page.getByText('сохранено изменений: 1')).toBeVisible();
  const saves = await studio.calls('SaveRows');
  expect(saves).toHaveLength(2);
  expect(saves[1]?.args[3]).toMatchObject([{ was: [{ column: 'PRICE', value: '11.00' }] }]);
});

test('edits whose commit got no answer are not called unsaved', async ({ studio }) => {
  await studio.open({ commitUnknown: true });
  await openData(studio, 'Склад');
  await studio.editCell(0, price, '12.50');
  await studio.button('Сохранить (1)').click();
  await expect(studio.page.getByText('Связь прервалась во время COMMIT')).toBeVisible();
  await expect(studio.page.getByText('не сохранено')).toBeHidden();
  await expect(studio.cell(0, price)).toHaveText('12.50'); // the edit is still there to compare
});

test('closing a table with unsaved edits asks', async ({ studio }) => {
  await studio.open();
  await openData(studio, 'Склад');
  await studio.editCell(0, price, '12.50');

  await studio.tab('GOODS').getByTitle('Закрыть').click();
  await expect(studio.page.locator('.modal')).toBeVisible();
  await studio.page.locator('.modal').getByRole('button', { name: 'Отмена' }).click();
  await expect(studio.cell(0, price)).toHaveText('12.50');
});

test('Ctrl+C copies the cell, Ctrl+Alt+C only saves', async ({ studio }) => {
  await studio.open();
  await openData(studio, 'Склад');
  const clipboard = () => studio.page.evaluate(() => window.e2e.clipboard);

  await studio.cell(1, price).click();
  await studio.page.keyboard.press('Control+KeyC');
  await expect.poll(clipboard).toEqual(['4.50']);

  await studio.editCell(1, price, '5.00');
  await studio.page.keyboard.press('Control+Alt+KeyC');
  await expect(studio.page.getByText('сохранено изменений: 1')).toBeVisible();
  expect(await clipboard()).toEqual(['4.50']);
});

test('the arrows go over the sections of a table', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.tree('GOODS').dblclick();
  await studio.section('Поля').focus();
  await studio.page.keyboard.press('ArrowLeft'); // round to the last one
  await expect(studio.section('DDL')).toHaveAttribute('aria-selected', 'true');
  await studio.page.keyboard.press('Home');
  await studio.page.keyboard.press('ArrowRight');
  await expect(studio.section('Ограничения')).toBeFocused();
  await expect(studio.button('Первичный ключ')).toBeDisabled();
});

test('the type of a column is typed in its cell', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await studio.tree('GOODS').dblclick();
  const row = page.locator('tr[data-column="1"]');
  const type = row.locator('td.type input').first();
  const definition = page.locator('.te-def-text');

  await type.fill('varchar(120)');
  await page.keyboard.press('Enter');
  await expect(type).toHaveValue('VARCHAR(120)');
  await expect(page.locator('tr[data-column="2"] td.type input').first()).toBeFocused();

  // What is not a type changes nothing.
  await type.fill('varchar(');
  await expect(type).toHaveClass('bad');
  await page.keyboard.press('ArrowUp');
  await expect(type).toHaveValue('VARCHAR(120)');

  await studio.button('Колонки').click();
  await page.getByText('Collate', { exact: true }).click();
  await type.focus();
  await row.getByLabel('Collate').selectOption('UNICODE_CI');
  await expect(definition).toHaveText('NAME VARCHAR(120) COLLATE UNICODE_CI');
  await row.getByLabel('Домен').selectOption('D_NAME');
  await expect(definition).toContainText('NAME D_NAME /* VARCHAR(200)');
});

test('rows are counted when asked, privileges are listed', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.tree('GOODS').dblclick();
  await studio.section('Данные').click();
  await studio.button('COUNT').click();
  await expect(studio.page.getByText(/^всего: 1\s234\s567$/)).toBeVisible();

  await studio.section('Права').click();
  await expect(studio.page.locator('.grants-grid tbody tr')).toHaveText(/R_READ\s*роль\s*SELECT/);
  await studio.button('Копировать GRANT').click();
  await expect
    .poll(() => studio.page.evaluate(() => window.e2e.clipboard.join()))
    .toContain('GRANT SELECT ON GOODS TO ROLE R_READ');
});

test('Delete writes NULL, a comma in a number is taken', async ({ studio }) => {
  await studio.open();
  await openData(studio, 'Склад');
  await studio.cell(0, 1).click();
  await studio.page.keyboard.press('Delete');
  await expect(studio.cell(0, 1)).toHaveText('<null>');
  await studio.cell(1, price).click();
  await studio.page.keyboard.type('7,25');
  await studio.page.keyboard.press('Enter');
  await expect(studio.cell(1, price)).toHaveText('7.25');

  await studio.button('Сохранить (2)').click();
  await expect(studio.page.getByText('сохранено изменений: 2')).toBeVisible();
  const [save] = await studio.calls('SaveRows');
  expect(save?.args[3]).toMatchObject([
    { values: [{ column: 'NAME', value: null }] },
    { values: [{ column: 'PRICE', value: '7.25' }] },
  ]);
});

test('a text of several lines is edited in a window and keeps their ends', async ({ studio }) => {
  await studio.open({ moreGoods: [['4', 'one\r\ntwo', '1.00']] });
  await openData(studio, 'Склад');

  await studio.cell(3, 1).dblclick();
  await studio.page.locator('.modal textarea').fill('one\ntwo!');
  await studio.page.locator('.modal').getByRole('button', { name: 'Применить' }).click();
  await studio.button('Сохранить (1)').click();

  await expect(studio.page.getByText('сохранено изменений: 1')).toBeVisible();
  const [save] = await studio.calls('SaveRows');
  expect(save?.args[3]).toMatchObject([{ values: [{ column: 'NAME', value: 'one\r\ntwo!' }] }]);
});

async function changeTable(studio: Studio) {
  await studio.connect('Склад');
  await studio.tree('GOODS').dblclick();
  const type = studio.page.locator('tr[data-column="1"] td.type input').first();
  await type.fill('varchar(120)');
  await studio.page.keyboard.press('Enter');
  await studio.button(/^Применить/).click();
}

test('a change of a table that failed leaves it as it was', async ({ studio }) => {
  await studio.open({ failedAlter: { steps: false } });
  await changeTable(studio);
  const dialog = studio.dialog('Применить изменения?');
  await expect(dialog).toContainText('одной транзакцией');
  await dialog.getByRole('button', { name: 'Применить' }).click();

  await expect(studio.page.getByText('таблица осталась прежней')).toBeVisible();
  const [run] = await studio.calls('RunScript');
  expect(run?.args.slice(3)).toEqual([false, false]);
  expect(await studio.calls('PlanRestore')).toHaveLength(0);
});

test('a change that stopped half way offers to bring back what it dropped', async ({ studio }) => {
  await studio.open({ failedAlter: { steps: true } });
  await changeTable(studio);
  const dialog = studio.dialog('Применить изменения?');
  await expect(dialog.getByLabel('По одной операции')).toBeChecked();
  await expect(dialog.getByLabel('По одной операции')).toBeDisabled();
  await dialog.getByRole('button', { name: 'Применить' }).click();

  const banner = studio.page.locator('.warn-banner');
  await expect(banner).toContainText('не созданы заново: FK_GOODS');
  await banner.getByRole('button', { name: 'Вернуть…' }).click();
  const restore = studio.dialog('Вернуть снятые ограничения и индексы?');
  await restore.getByRole('button', { name: 'Вернуть' }).click();
  await expect(banner).toBeHidden();
  const runs = await studio.calls('RunScript');
  expect(runs.map((r) => r.args[4])).toEqual([true, false]);
});
