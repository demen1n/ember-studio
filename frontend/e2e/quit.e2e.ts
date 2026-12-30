import { expect, type Studio, test } from './studio';

test.describe('tabs not saved keep the window open', () => {
  const unsaved = (studio: Studio) =>
    studio.page.getByRole('alertdialog', { name: 'Вкладки не сохранены' });
  const text = 'select 42 from goods';

  async function closeUnsaved(studio: Studio, failures: number) {
    await studio.open({ failures: { SaveDrafts: failures } });
    await studio.connect('Склад');
    await studio.typeSql(text);
    await studio.emit('app:closing');
    await expect(unsaved(studio)).toContainText('Соединение с сервером потеряно');
    await expect.poll(() => studio.calls('HoldClose')).not.toHaveLength(0);
    expect(await studio.calls('Quit')).toHaveLength(0);
  }

  test('a retry saves them and closes', async ({ studio }) => {
    await studio.open({ failures: { SaveDrafts: 1000 } });
    await studio.connect('Склад');
    await studio.typeSql(text);
    await studio.emit('app:closing');
    await expect(unsaved(studio)).toBeVisible();

    // Still no space.
    const before = (await studio.calls('SaveDrafts')).length;
    await studio.button('Повторить').click();
    await expect.poll(async () => (await studio.calls('SaveDrafts')).length).toBe(before + 1);
    await expect(studio.button('Повторить')).toBeEnabled();
    expect(await studio.calls('Quit')).toHaveLength(0);

    await studio.page.evaluate(() => {
      window.e2e.failures['SaveDrafts'] = 0;
    });
    await studio.button('Повторить').click();
    await expect.poll(() => studio.calls('Quit')).toHaveLength(1);
    expect(JSON.stringify((await studio.calls('SaveDrafts')).at(-1)?.args)).toContain(text);
  });

  test('the user goes back to the editor', async ({ studio }) => {
    await closeUnsaved(studio, 1000);
    await studio.button('Вернуться в редактор').click();
    await expect(unsaved(studio)).toBeHidden();
    await expect(studio.page.locator('.monaco-editor:visible').first()).toContainText(/select\s42/);
    expect(await studio.calls('Quit')).toHaveLength(0);
    // The next attempt asks again.
    await studio.emit('app:closing');
    await expect(unsaved(studio)).toBeVisible();
  });

  test('the user closes and loses them', async ({ studio }) => {
    await closeUnsaved(studio, 1000);
    await studio.button('Выйти без сохранения').click();
    await expect.poll(() => studio.calls('Quit')).toHaveLength(1);
  });

  test('those of a closed connection too', async ({ studio }) => {
    await studio.open({ failures: { SaveDrafts: 1000 } });
    await studio.connect('Склад');
    await studio.typeSql(text);
    await studio.page.locator('.workspace:visible').getByTitle('Отключиться').first().click();
    await expect(studio.page.locator('.workspace')).toHaveCount(0);
    await studio.emit('app:closing');
    await expect(unsaved(studio)).toBeVisible();
    expect(await studio.calls('Quit')).toHaveLength(0);

    // A new connection shows them, not the older file.
    await studio.button('Вернуться в редактор').click();
    await studio.connect('Склад');
    await expect(studio.page.locator('.monaco-editor:visible').first()).toContainText(/select\s42/);
  });

  test('after the question about lost work too', async ({ studio }) => {
    await studio.open({ failures: { SaveDrafts: 1000 } });
    await studio.connect('Склад');
    await studio.run('update goods set price = 1');
    await expect(studio.page.getByRole('group', { name: 'Транзакция' })).toContainText(
      'незакоммиченные',
    );
    await studio.emit('app:closing');
    await studio.button('Закрыть программу').click();
    await expect(unsaved(studio)).toBeVisible();
    expect(await studio.calls('Quit')).toHaveLength(0);
  });
});
