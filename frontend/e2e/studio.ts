import { type Locator, type Page, expect, test as base } from '@playwright/test';

import { type BackendOptions, type Call, installBackend } from './backend';
import { installTables } from './tables';

// Studio is the program on the screen, in the words of its user.
export class Studio {
  constructor(
    readonly page: Page,
    private readonly origin: string,
  ) {}

  readonly problems: string[] = [];

  async open(options: BackendOptions = {}) {
    this.page.on('pageerror', (e) => this.problems.push(`page error: ${e.message}`));
    this.page.on('console', (m) => {
      if (m.type() === 'error') this.problems.push(`console: ${m.text()}`);
    });
    // The program works offline: whatever leaves the page is a bug.
    this.page.on('request', (r) => {
      const url = r.url();
      if (!url.startsWith(this.origin) && !/^(data|blob):/.test(url)) {
        this.problems.push(`request to ${url}`);
      }
    });
    await this.page.addInitScript(installBackend, options);
    await this.page.addInitScript(installTables, options);
    await this.page.goto('/');
  }

  async connect(name: string) {
    await this.page.getByText(name, { exact: true }).dblclick();
    await expect(this.tree('GOODS')).toBeVisible();
  }

  tree(name: string): Locator {
    return this.page.locator('.tree .tree-node').filter({ hasText: new RegExp(`^\\s*${name}$`) });
  }

  button(name: string | RegExp): Locator {
    return this.page.getByRole('button', { name, exact: typeof name === 'string' });
  }

  tab(name: string): Locator {
    return this.page.getByRole('tab', { name });
  }

  // section is a tab inside of a view.
  section(name: string): Locator {
    return this.page.locator('.sub-tabs').getByRole('tab', { name, exact: true });
  }

  // dialog is the question with this heading.
  dialog(heading: string | RegExp): Locator {
    return this.page
      .locator('.modal')
      .filter({ has: this.page.getByRole('heading', { name: heading }) });
  }

  // cell is a cell of the shown grid, by the number of its row and column.
  cell(row: number, col: number): Locator {
    return this.page.locator(
      `[role="row"][row-index="${String(row)}"] [role="gridcell"][col-id="${String(col)}"]:visible`,
    );
  }

  async editCell(row: number, col: number, value: string) {
    await this.cell(row, col).click();
    await this.page.keyboard.type(value);
    await this.page.keyboard.press('Enter');
    await expect(this.cell(row, col)).toHaveText(value);
  }

  // typeSql replaces the text of the shown SQL editor.
  async typeSql(text: string) {
    await this.page.locator('.monaco-editor:visible').first().click();
    await this.page.keyboard.press('Control+KeyA');
    await this.page.keyboard.type(text);
  }

  async run(text: string) {
    const before = (await this.calls('Execute')).length;
    await this.typeSql(text);
    await this.page.keyboard.press('F9');
    await expect.poll(async () => (await this.calls('Execute')).length).toBe(before + 1);
  }

  emit(event: string, data?: unknown) {
    return this.page.evaluate(
      ([e, d]) => {
        window.e2e.emit(e as string, d);
      },
      [event, data],
    );
  }

  // calls lists the calls of one method of the core.
  calls(name: string): Promise<Call[]> {
    return this.page.evaluate((n) => window.e2e.calls.filter((c) => c.name === n), name);
  }
}

// test gives every test a studio, and fails it for any error of the page.
export const test = base.extend<{ studio: Studio }>({
  studio: async ({ page, baseURL }, provide) => {
    const studio = new Studio(page, baseURL ?? '');
    await provide(studio);
    const missing = await page.evaluate(() => window.e2e.missing);
    studio.problems.push(...missing.map((name) => `the mock backend has no ${name}`));
    // The program logs what it could not do.
    studio.problems.push(
      ...(await studio.calls('LogClient')).map((c) => `log: ${c.args.join(' ')}`),
    );
    expect(studio.problems).toEqual([]);
  },
});

export { expect };
