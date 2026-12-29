import type { Studio } from './studio';
import { expect, test } from './studio';

// openList types an alias inside of a query and waits for its columns.
async function openList(studio: Studio) {
  const { page } = studio;
  await studio.open();
  await studio.connect('Склад');
  await studio.typeSql('select  from goods t');
  await page.keyboard.press('Home');
  for (let i = 0; i < 'select '.length; i++) await page.keyboard.press('ArrowRight');
  await page.keyboard.type('t.');
  const list = page.locator('.suggest-widget.visible');
  await expect(list.locator('.monaco-list-row')).toHaveCount(4);
  await expect(list.locator('.monaco-list-row.focused')).toContainText('ID');
  return { page, marked: list.locator('.column-marked'), list, text: page.locator('.view-line') };
}

test('Shift+Down marks columns and Enter inserts them all', async ({ studio }) => {
  const { page, marked, text } = await openList(studio);
  await page.keyboard.press('Shift+ArrowDown');
  await expect(marked).toHaveCount(2);
  await page.keyboard.press('Shift+ArrowDown');
  await page.keyboard.press('Shift+ArrowDown');
  await page.keyboard.press('Shift+ArrowDown'); // the end of the list
  await expect(marked).toHaveCount(4);
  await page.keyboard.press('Shift+ArrowUp');
  await expect(marked).toHaveCount(3);
  await page.keyboard.press('Enter');
  await expect(text).toHaveText(/^select\st\.ID,\st\.NAME,\st\.PRICE\sfrom\sgoods\st$/);

  // The cursor is after them, and one undo takes all of them away.
  await page.keyboard.type('!');
  await expect(text).toHaveText(/PRICE!\sfrom/);
  await page.keyboard.press('Control+KeyZ');
  await page.keyboard.press('Control+KeyZ');
  await expect(text).toHaveText(/^select\st\.\sfrom\sgoods\st$/);
});

test('without marks the list inserts one column, as before', async ({ studio }) => {
  const { page, marked, text } = await openList(studio);
  await page.keyboard.press('Shift+ArrowDown');
  await expect(marked).toHaveCount(2);
  await page.keyboard.press('ArrowDown'); // without Shift the marks are gone
  await expect(marked).toHaveCount(0);
  await page.keyboard.press('Enter');
  await expect(text).toHaveText(/^select\st\.PRICE\sfrom\sgoods\st$/);
});

test('marked columns replace the letters typed, Tab inserts too', async ({ studio }) => {
  const { page, marked, list, text } = await openList(studio);
  await page.keyboard.press('Shift+ArrowDown');
  await page.keyboard.type('p'); // PRICE and PLACE
  await expect(list.locator('.monaco-list-row')).toHaveCount(2);
  await expect(marked).toHaveCount(0);
  await page.keyboard.press('Shift+ArrowDown');
  await expect(marked).toHaveCount(2);
  await page.keyboard.press('Tab');
  await expect(text).toHaveText(/^select\st\.(PRICE,\st\.PLACE|PLACE,\st\.PRICE)\sfrom\sgoods\st$/);
});
