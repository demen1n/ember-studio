import { expect, type Studio, test } from './studio';

const lineInput = (studio: Studio) =>
  studio.page.locator('.quick-input-widget input:visible').first();

for (const keys of ['Alt+KeyG', 'Control+KeyG']) {
  test(`${keys} goes to a line by its number`, async ({ studio }) => {
    await studio.open();
    await studio.connect('Склад');
    await studio.typeSql('one\ntwo\nthree');
    await studio.page.keyboard.press(keys);
    await expect(lineInput(studio)).toBeFocused();
    await studio.page.keyboard.type('2');
    await studio.page.keyboard.press('Enter');
    await expect(lineInput(studio)).toBeHidden();
    await studio.page.keyboard.type('X');
    await expect(studio.page.locator('.view-line').nth(1)).toHaveText('Xtwo');
  });
}

test('go to line is in the menu of the editor', async ({ studio }) => {
  await studio.open();
  await studio.connect('Склад');
  await studio.typeSql('one');
  await studio.page.locator('.view-line').first().click({ button: 'right' });
  // The menu of Monaco takes no clicks right after it opens.
  const item = studio.page.getByRole('menuitem', { name: 'Перейти к строке…' });
  await expect(async () => {
    await item.click({ timeout: 500 });
    await expect(item).toBeHidden({ timeout: 200 });
  }).toPass();
  await expect(lineInput(studio)).toBeFocused();
});
