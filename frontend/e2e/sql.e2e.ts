import { expect, test } from './studio';

test.beforeEach(async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
});

test('a query shows its rows and opens a transaction', async ({ studio }) => {
  await studio.run('select * from goods');

  await expect(studio.cell(1, 1)).toHaveText('Гайка М6');
  const tx = studio.page.getByRole('group', { name: 'Транзакция' });
  await expect(tx).toContainText('Транзакция открыта');

  // Nothing was changed: Rollback does not ask.
  await tx.getByRole('button', { name: 'Rollback' }).click();
  await expect(tx).toContainText('Нет транзакции');
});

test('changes are committed after a question', async ({ studio }) => {
  await studio.run('update goods set price = 1');
  const tx = studio.page.getByRole('group', { name: 'Транзакция' });
  await expect(tx).toContainText('Есть незакоммиченные изменения');

  await studio.page.keyboard.press('Control+Alt+KeyC');
  const question = studio.dialog('Закоммитить изменения?');
  await expect(question).toBeVisible();
  await studio.page.keyboard.press('Escape');
  await expect(question).toBeHidden();
  expect(await studio.calls('Commit')).toHaveLength(0);

  await studio.page.keyboard.press('Control+Alt+KeyC');
  await studio.page.keyboard.press('Enter');
  await expect(tx).toContainText('Нет транзакции');
  expect(await studio.calls('Commit')).toHaveLength(1);
});

test('a COMMIT typed in the text asks as the button does', async ({ studio }) => {
  await studio.run('update goods set price = 1');
  await studio.typeSql('commit');
  await studio.page.keyboard.press('F9');
  const question = studio.dialog('Закоммитить изменения?');
  await expect(question).toBeVisible();
  await studio.page.keyboard.press('Escape');
  await expect(question).toBeHidden();
  const tx = studio.page.getByRole('group', { name: 'Транзакция' });
  await expect(tx).toContainText('Есть незакоммиченные изменения');
  expect(await studio.calls('Execute')).toHaveLength(1);

  await studio.page.keyboard.press('F9');
  await expect(question).toBeVisible();
  await studio.page.keyboard.press('Enter');
  await expect(tx).toContainText('Нет транзакции');
  expect(await studio.calls('Execute')).toHaveLength(2);
});

test('a COMMIT with nothing to lose does not ask', async ({ studio }) => {
  await studio.run('select * from goods');
  await studio.run('commit');
  const tx = studio.page.getByRole('group', { name: 'Транзакция' });
  await expect(tx).toContainText('Нет транзакции');
});

test('the history is cleared after a question', async ({ studio }) => {
  await studio.section('История').click();
  const entry = studio.page.getByText('select 1 from old');
  await expect(entry).toBeVisible();
  await studio.button('Очистить…').click();
  const question = studio.dialog('Очистить историю запросов?');
  await question.getByRole('button', { name: 'Отмена' }).click();
  await expect(entry).toBeVisible();
  await studio.button('Очистить…').click();
  await question.getByRole('button', { name: 'Очистить' }).click();
  await expect(entry).toBeHidden();
  await expect(studio.button('Очистить…')).toBeDisabled();
});

test('query tabs share the transaction, and the control says so', async ({ studio }) => {
  await studio.run('update goods set price = 1');
  await studio.page.keyboard.press('Control+KeyT');

  const tx = studio.page.getByRole('group', { name: 'Транзакция' }).filter({ visible: true });
  await expect(tx).toContainText('общая, запросов: 2');
  await expect(tx).toContainText('Есть незакоммиченные изменения');
});

test('an error of the server is shown and marked in the text', async ({ studio }) => {
  await studio.run('selekt 1');

  await expect(studio.page.getByText('Token unknown: SELEKT').first()).toBeVisible();
  await expect(studio.page.locator('.monaco-editor .squiggly-error')).toBeVisible();
});

test('closing an editor with changes asks what to do with them', async ({ studio }) => {
  await studio.run('update goods set price = 1');
  const close = studio.tab('SQL').first().getByTitle('Закрыть');

  await close.click();
  const question = studio.dialog('Закрыть «SQL»?');
  await question.getByRole('button', { name: 'Отмена' }).click();
  expect(await studio.calls('AbortDoc')).toHaveLength(0);

  await close.click();
  await question.getByRole('button', { name: 'Rollback' }).click();
  await expect(question).toBeHidden();
  expect(await studio.calls('AbortDoc')).toHaveLength(1);
  expect(await studio.calls('CloseDoc')).toHaveLength(0); // it would commit
});

test('a lost connection tells that the changes are gone', async ({ studio }) => {
  await studio.run('update goods set price = 1');
  const [call] = await studio.calls('Execute');
  const docId = String(call?.args[1]).split('/')[0];

  await studio.emit('tx:lost', { connId: 'c-dev', docId, dirty: true });

  await expect(
    studio.page.getByText('Незакоммиченные изменения этого редактора потеряны'),
  ).toBeVisible();
  await expect(studio.page.getByRole('group', { name: 'Транзакция' })).toContainText(
    'Нет транзакции',
  );
});

test('a connection lost during a commit does not tell that the changes are gone', async ({
  studio,
}) => {
  await studio.run('update goods set price = 1');
  const [call] = await studio.calls('Execute');
  const docId = String(call?.args[1]).split('/')[0];

  await studio.emit('tx:lost', { connId: 'c-dev', docId, dirty: true, unknown: true });

  await expect(studio.page.getByText('Неизвестно, сохранились ли изменения')).toBeVisible();
  await expect(studio.page.getByText('сервер их откатил')).toBeHidden();
});

test('Alt+Shift+F formats the text, Ctrl+Z takes it back', async ({ studio }) => {
  await studio.typeSql('select 1 from goods');
  const lines = studio.page.locator('.monaco-editor:visible .view-line');

  await studio.page.keyboard.press('Alt+Shift+KeyF');
  await expect(lines).toHaveCount(2);
  await studio.page.keyboard.press('Alt+Shift+KeyF');
  await expect(studio.page.locator('.message', { hasText: /^Менять нечего/ })).toBeVisible();

  await studio.page.keyboard.press('Control+KeyZ');
  await expect(lines).toHaveCount(1);
});

test('a result is compared with one kept before', async ({ studio }) => {
  await studio.run('select * from goods');
  await studio.button('Запомнить').click();
  await expect(studio.button('Запомнен')).toBeVisible();
  // The mock answers as if a price and a row had changed meanwhile.
  await studio.run('select changed from goods');

  await studio.button('Сравнить').last().click();
  const dialog = studio.dialog('Сравнение результатов');
  await expect(dialog).toContainText('Склад: select * from goods');
  await expect(dialog.getByRole('checkbox', { name: 'ID' })).toBeChecked();
  await expect(dialog.getByRole('status')).toHaveText(
    /изменена: 1\s*нет в новом: 1\s*только в новом: 1\s*совпадает: 1/,
  );
  await expect(dialog.getByRole('gridcell', { name: '10.00 → 11.00' })).toBeVisible();
  await studio.page.keyboard.press('Escape');
  await expect(dialog).toBeHidden();
});

test('a snippet of the user is offered and inserted', async ({ studio }) => {
  await studio.page.keyboard.press('Control+Shift+KeyP');
  await studio.page.keyboard.type('сниппеты');
  await studio.page.keyboard.press('Enter');
  const dialog = studio.dialog('Сниппеты');
  await dialog.getByRole('button', { name: '+ Добавить' }).click();
  await dialog.getByRole('button', { name: 'Сохранить' }).click();
  await expect(dialog).toContainText('У сниппета нет сокращения');
  await dialog.getByLabel('Сокращение').fill('sdb');
  await dialog.getByLabel('Текст').fill('select ${1:x} from RDB$DATABASE');
  await dialog.getByRole('button', { name: 'Сохранить' }).click();
  await expect(dialog).toBeHidden();

  await studio.typeSql('sdb');
  await expect(studio.page.locator('.suggest-widget.visible')).toContainText('сниппет');
  await studio.page.keyboard.press('Enter');
  await studio.page.keyboard.type('42'); // over the first place
  await expect(studio.page.locator('.monaco-editor:visible .view-line').first()).toHaveText(
    /^select\s42\sfrom\sRDB\$DATABASE$/,
  );
});

test('closed query tabs do not stay in memory', async ({ studio }) => {
  const { page } = studio;
  await page.evaluate(() => {
    const w = window as unknown as { seen: WeakRef<Element>[] };
    w.seen = [];
    new MutationObserver(() => {
      for (const el of document.querySelectorAll('.query-tab-body')) {
        if (!w.seen.some((r) => r.deref() === el)) w.seen.push(new WeakRef(el));
      }
    }).observe(document.body, { childList: true, subtree: true });
  });
  const tabs = page.locator('.query-tab');
  for (let n = 2; n <= 5; n++) {
    await page.keyboard.press('Control+KeyT');
    await expect(tabs).toHaveCount(n);
    await expect(page.locator('.monaco-editor:visible').first()).toBeVisible();
  }
  for (let n = 4; n >= 1; n--) {
    await page.keyboard.press('Control+KeyW');
    await expect(tabs).toHaveCount(n);
  }
  const alive = () =>
    page.evaluate(
      () =>
        (window as unknown as { seen: WeakRef<Element>[] }).seen.filter(
          (r) => r.deref()?.isConnected === false,
        ).length,
    );
  const cdp = await page.context().newCDPSession(page);
  // The last closed one may be held by React until the next change.
  await expect
    .poll(async () => {
      await cdp.send('HeapProfiler.collectGarbage');
      return alive();
    })
    .toBeLessThanOrEqual(1);
});

test('an export counts the rows and is stopped', async ({ studio }) => {
  await studio.run('select * from goods');
  await expect(studio.cell(1, 1)).toHaveText('Гайка М6');
  await studio.button('CSV').click();

  await expect(studio.page.getByText(/Экспорт… строк: 1\s500/)).toBeVisible();
  await studio.button('Прервать').click();
  await expect(studio.page.getByText('Экспорт прерван, файл не записан')).toBeVisible();
  await expect(studio.cell(1, 1)).toHaveText('Гайка М6');
  const [call] = await studio.calls('Export');
  expect(call?.args[4]).toEqual({ format: 'csv', dateFormat: 'dmy', decimalMark: 'comma' });
});
