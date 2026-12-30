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

test('two connections to one database keep the tabs of both', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await studio.typeSql('select 1 from goods');

  await page.locator('.workspace:visible .conn-add').click();
  await page.locator('.picker-modal .picker-name').filter({ hasText: 'Склад' }).dblclick();
  await expect(page.locator('.picker-modal')).toBeHidden();
  await expect(page.locator('.workspace')).toHaveCount(2);
  const text = page.locator('.monaco-editor:visible .view-lines').first();
  await expect(text).toHaveText('');
  await studio.typeSql('select 2 from stock');

  const saved = async () => JSON.stringify((await studio.calls('SaveDrafts')).at(-1)?.args ?? []);
  await expect.poll(saved).toMatch(/select 1 from goods.*select 2 from stock/);

  await page.reload();
  await studio.connect('Склад');
  await expect(studio.tab('SQL')).toHaveCount(2);
});

test('one view edited differently in two connections keeps both texts', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  const edit = async (text: string) => {
    await page.locator('.workspace:visible .tree-group', { hasText: 'Представления' }).click();
    await page
      .locator('.workspace:visible .tree .tree-node')
      .filter({ hasText: /^\s*V_GOODS$/ })
      .dblclick();
    await expect(page.locator('.routine-editor:visible .monaco-editor').first()).toBeVisible();
    await studio.typeSql(text);
  };
  await studio.connect('Склад');
  await edit('create view one');
  await page.locator('.workspace:visible .conn-add').click();
  await page.locator('.picker-modal .picker-name').filter({ hasText: 'Склад' }).dblclick();
  await expect(page.locator('.workspace')).toHaveCount(2);
  await expect(page.locator('.picker-modal')).toBeHidden();
  await edit('create view two');

  const saved = async () => JSON.stringify((await studio.calls('SaveDrafts')).at(-1)?.args ?? []);
  await expect.poll(saved).toMatch(/create view one.*create view two/);

  await page.reload();
  await studio.connect('Склад');
  const tabs = studio.tab('V_GOODS');
  await expect(tabs).toHaveCount(2);
  const text = page.locator('.routine-editor:visible .monaco-editor').first();
  await tabs.first().click();
  await expect(text).toContainText(/view\sone/);
  await tabs.last().click();
  await expect(text).toContainText(/view\stwo/);
});

test('tabs that were not read or saved are told about', async ({ studio }) => {
  await studio.open({ failures: { Drafts: 1, SaveDrafts: 1 } });
  await studio.connect('Склад');
  const banner = studio.page.locator('.error-banner');
  await expect(banner).toBeVisible();
  await banner.getByRole('button', { name: 'Скрыть' }).click();
  await expect(banner).toContainText('Вкладки не сохранены');
  await banner.getByRole('button', { name: 'Скрыть' }).click();
  await expect(banner).toBeHidden();

  // The next change saves everything.
  await studio.typeSql('select 42 from goods');
  await expect
    .poll(async () => JSON.stringify((await studio.calls('SaveDrafts')).at(-1)?.args ?? []))
    .toContain('select 42');
  await expect(banner).toBeHidden();
});

test('a list of connections that was not read is told about', async ({ studio }) => {
  await studio.open({ failures: { Profiles: 1 } });
  const banner = studio.page.locator('.error-banner');
  await expect(banner).toBeVisible();
  await banner.getByRole('button', { name: 'Скрыть' }).click();
  await expect(banner).toBeHidden();
  await expect(studio.button('Новое подключение')).toBeVisible();
});

test('Ctrl+P opens an object by a part of its name', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');

  await studio.page.keyboard.press('Control+KeyP');
  await studio.page.keyboard.type('goo');
  await studio.page.keyboard.press('Enter');

  await expect(studio.tab('GOODS')).toHaveAttribute('aria-selected', 'true');
});

test('Alt+Left and Alt+Right go over the tabs, closed objects too', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.tree('GOODS').dblclick();
  await expect(studio.tab('GOODS')).toHaveAttribute('aria-selected', 'true');
  await studio.tree('STOCK').dblclick();
  await expect(studio.tab('STOCK')).toHaveAttribute('aria-selected', 'true');
  await studio.tab('GOODS').getByTitle('Закрыть').click();

  await studio.tab('STOCK').click();
  await studio.page.keyboard.press('Alt+ArrowLeft');
  await expect(studio.tab('GOODS')).toHaveAttribute('aria-selected', 'true');
  await studio.page.keyboard.press('Alt+ArrowLeft');
  await expect(studio.tab('SQL').first()).toHaveAttribute('aria-selected', 'true');
  await studio.page.keyboard.press('Alt+ArrowRight');
  await studio.page.keyboard.press('Alt+ArrowRight');
  await expect(studio.tab('STOCK')).toHaveAttribute('aria-selected', 'true');
});

test('a favorite is at the top of the tree, after a restart too', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.tree('STOCK').click({ button: 'right' });
  await studio.page.getByRole('menuitem', { name: 'Добавить в избранное' }).click();

  const group = studio.page.locator('.tree > div').first();
  await expect(group).toContainText(/Избранное.*STOCK/);
  await expect.poll(async () => (await studio.calls('SaveSettings')).length).toBeGreaterThan(0);

  await studio.page.reload();
  await studio.connect('Склад');
  await expect(group).toContainText(/Избранное.*STOCK/);

  // In the palette it goes before the others.
  await studio.page.keyboard.press('Control+KeyP');
  await expect(studio.page.getByRole('option').first()).toContainText('STOCK');
  await studio.page.keyboard.press('Escape');

  await group.locator('.tree-children .tree-node').click({ button: 'right' });
  await studio.page.getByRole('menuitem', { name: 'Убрать из избранного' }).click();
  await expect(group).not.toContainText('Избранное');
});

test('the scale changes the interface and the mouse still finds its place', async ({ studio }) => {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  const run = studio.button('Выполнить').first();
  const height = async () => (await run.boundingBox())?.height;
  expect(await height()).toBe(24);
  await page.keyboard.press('Control+Shift+KeyP');
  await page.keyboard.type('настройки');
  await page.keyboard.press('Enter');
  await page.getByLabel('Масштаб интерфейса').selectOption('150');
  expect(await height()).toBe(36);
  await page.locator('.modal').getByRole('button', { name: 'Закрыть' }).click();

  await studio.typeSql('select 1 from goods');
  await page.locator('.view-line').first().getByText('goods').dblclick();
  await page.keyboard.type('stock');
  await expect(page.locator('.view-line').first()).toHaveText(/^select\s1\sfrom\sstock$/);
});

test('F9 pressed twice runs a statement once', async ({ studio }) => {
  await studio.open({ delays: { PlanRun: 200 } });
  await studio.connect('Склад');
  await studio.typeSql('update goods set price = price * 2');
  await studio.page.keyboard.press('F9');
  await studio.page.keyboard.press('F9');
  await expect(studio.page.getByRole('group', { name: 'Транзакция' })).toContainText(
    'Есть незакоммиченные изменения',
  );
  await expect.poll(async () => (await studio.calls('PlanRun')).length).toBe(1);
  expect(await studio.calls('Execute')).toHaveLength(1);
});

test('a tab with a running query asks before it closes', async ({ studio }) => {
  await studio.open({ delays: { Execute: 60_000 }, failures: { AbortDoc: 1 } });
  await studio.connect('Склад');
  await studio.run('select * from goods');
  const close = studio.page.locator('.doc-tab').getByTitle('Закрыть', { exact: true });

  await close.click();
  const question = studio.dialog(/Закрыть «/);
  await expect(question).toContainText('выполняется запрос');
  await question.getByRole('button', { name: 'Отмена' }).click();
  expect(await studio.calls('AbortDoc')).toHaveLength(0);

  // The server refuses: the tab stays and says why.
  await close.click();
  await question.getByRole('button', { name: 'Остановить и закрыть' }).click();
  await expect(studio.page.locator('.error-banner')).toContainText('не закрыта: Соединение');
  await expect(close).toHaveCount(1);

  await close.click();
  await question.getByRole('button', { name: 'Остановить и закрыть' }).click();
  await expect(close).toHaveCount(0);
  await expect(studio.page.locator('.error-banner')).toBeHidden();
});

test('a clean tab that failed to close says so', async ({ studio }) => {
  await studio.open({ failures: { AbortDoc: 1 } });
  await studio.connect('Склад');
  const close = studio.page.locator('.doc-tab').getByTitle('Закрыть', { exact: true });
  await close.click();
  await expect(studio.page.locator('.error-banner')).toContainText('не закрыта');
  await expect(close).toHaveCount(1);
});

test('disconnecting asks while a query runs', async ({ studio }) => {
  await studio.open({ delays: { Execute: 60_000 } });
  await studio.connect('Склад');
  await studio.run('select * from goods');

  await studio.page.locator('.workspace:visible').getByTitle('Отключиться').first().click();
  const question = studio.dialog('Отключиться от «Склад»?');
  await expect(question).toContainText('запросы');
  await question.getByRole('button', { name: 'Отмена' }).click();
  expect(await studio.calls('Disconnect')).toHaveLength(0);
});

test('closing the window asks while a query runs', async ({ studio }) => {
  await studio.open({ delays: { Execute: 60_000 } });
  await studio.connect('Склад');
  await studio.run('select * from goods');

  await expect(studio.page.locator('.doc-mark.running')).toBeVisible();
  await studio.emit('app:closing');
  const question = studio.page.getByRole('alertdialog', { name: 'Закрыть Ember Studio?' });
  await expect(question).toContainText('выполняется');
  expect(await studio.calls('Quit')).toHaveLength(0);
});
