import { expect, test } from './studio';

test('the window closes at once when nothing is lost', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.run('select * from goods');

  await studio.emit('app:closing');

  await expect.poll(() => studio.calls('Quit')).toHaveLength(1);
  expect(await studio.calls('HoldClose')).toHaveLength(0);
});

test('closing the window with uncommitted changes asks', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.run('update goods set price = 1');
  await expect(studio.page.getByRole('group', { name: 'Транзакция' })).toContainText(
    'незакоммиченные',
  );
  await studio.tree('STOCK').dblclick();
  await expect(studio.tab('STOCK')).toHaveAttribute('aria-selected', 'true');

  await studio.emit('app:closing');
  const question = studio.page.getByRole('alertdialog', { name: 'Закрыть Ember Studio?' });
  await expect(question).toContainText('Склад');
  expect(await studio.calls('HoldClose')).toHaveLength(1);

  // The question leads to the tab with the changes.
  await question.getByRole('button', { name: 'SQL' }).click();
  await expect(question).toBeHidden();
  await expect(studio.tab('SQL').first()).toHaveAttribute('aria-selected', 'true');
  expect(await studio.calls('Quit')).toHaveLength(0);

  await studio.emit('app:closing');
  await question.getByRole('button', { name: 'Закрыть программу' }).click();
  await expect.poll(() => studio.calls('Quit')).toHaveLength(1);
});

test('tabs come back after a restart', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.typeSql('select 42 from goods');
  await studio.tree('GOODS').dblclick();
  await expect(studio.tab('GOODS')).toBeVisible();
  await expect
    .poll(async () => JSON.stringify((await studio.calls('SaveDrafts')).at(-1)?.args ?? []))
    .toMatch(/select 42.*GOODS/);

  await studio.page.reload();
  await studio.connect('Склад');

  await expect(studio.tab('GOODS')).toHaveAttribute('aria-selected', 'true');
  await studio.tab('SQL').first().click();
  await expect(studio.page.locator('.monaco-editor:visible .view-lines').first()).toContainText(
    /select\s42/,
  );
});

test('Ctrl+P opens an object by a part of its name', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');

  await studio.page.keyboard.press('Control+KeyP');
  await studio.page.keyboard.type('goo');
  await studio.page.keyboard.press('Enter');

  await expect(studio.tab('GOODS')).toHaveAttribute('aria-selected', 'true');
});
