import { expect, type Studio, test } from './studio';

// The pasted rows have no ID, which is NOT NULL.
async function openLoad(studio: Studio) {
  await studio.connect('Склад');
  await studio.tree('GOODS').dblclick();
  await studio.button('Импорт…').click();
  await studio.button('Вставить из буфера обмена').click();
  await studio.button('Далее').click();
  await expect(studio.page.getByText('Столбцов в файле: 1')).toBeVisible();
  await expect(studio.page.getByText('ID: NOT NULL без значения')).toBeVisible();
  await studio.button('Далее').click();
  await expect(studio.page.getByText('INSERT INTO GOODS (NAME)')).toBeVisible();
}

test('the last step tells why a load cannot start', async ({ studio }) => {
  await studio.open();
  await openLoad(studio);
  await expect(studio.page.getByText('ID: NOT NULL без значения и без умолчания')).toBeVisible();
  await expect(studio.button('Загрузить')).toBeDisabled();
  await expect(studio.button('Пробный прогон')).toBeDisabled();
});

test('a field that a trigger may fill does not stop a load', async ({ studio }) => {
  await studio.open({ triggered: true });
  await openLoad(studio);
  await expect(studio.page.getByText('его должен подставить триггер')).toBeVisible();
  await studio.button('Загрузить').click();
  await expect.poll(async () => (await studio.calls('StartImport')).length).toBe(1);
});
