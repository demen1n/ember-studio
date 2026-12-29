import type { api, config, ddl, query } from '../src/wailsjs/go/models';

// Plain is a model of the bindings as JSON: without the methods of its class.
type Plain<T> = T extends (infer U)[]
  ? Plain<U>[]
  : T extends object
    ? { [K in keyof T as K extends 'convertValues' ? never : K]: Plain<T[K]> }
    : T;

export interface BackendOptions {
  drafts?: Partial<Plain<config.Draft>>[];
  // Rows of GOODS that somebody else changed after the page read them:
  // ID to the price in the database.
  changedByOthers?: Record<string, string>;
  // How many of the first calls of a method fail: the connection is lost.
  failures?: Record<string, number>;
  moreGoods?: unknown[][]; // rows of GOODS after the usual ones
  pageSize?: number; // rows of GOODS that a query and a Fetch give at once
  binaryNames?: boolean; // NAME is a binary BLOB in the data tab
  // The first page of a query is not all: Fetch gives one more row.
  moreRows?: boolean;
  delays?: Record<string, number>; // ms before a method answers
  // The first change of a table fails, run step by step or in one transaction.
  failedAlter?: { steps: boolean };
  // The connection is lost while the server runs a COMMIT.
  commitUnknown?: boolean;
  crashedAt?: string; // the previous run crashed then
  latest?: string; // version of the latest release
  triggered?: boolean; // GOODS has a BEFORE INSERT trigger
}

export interface Call {
  name: string;
  args: unknown[];
}

// E2E is what the page gives to the tests.
export interface E2E {
  calls: Call[];
  clipboard: string[]; // texts put on it
  html?: string[]; // the same as HTML, where a test catches it
  missing: string[]; // methods called that the mock does not have
  emit: (event: string, data?: unknown) => void;
}

declare global {
  interface Window {
    e2e: E2E;
    e2eJobs?: Record<string, unknown>; // see jobs.ts
  }
}

// installBackend stands in for the Go side. It runs in the page before its
// scripts, so it must not use anything from outside of itself.
export function installBackend(options: BackendOptions) {
  const profile = (id: string, name: string, env: string) => ({
    id,
    name,
    host: 'db.example',
    port: 3050,
    database: 'demo',
    user: 'APP',
    role: '',
    charset: 'UTF8',
    env,
    readOnly: false,
    tx: {},
    hasPassword: true,
  });
  const profiles = [profile('dev', 'Склад', 'dev'), profile('prod', 'Бухгалтерия', 'prod')];

  // The only table: goods with a price.
  const goods = [
    ['1', 'Болт М6', '10.00'],
    ['2', 'Гайка М6', '4.50'],
    ['3', 'Шайба', '1.20'],
    ...(options.moreGoods ?? []),
  ];
  let read = 0; // rows of the open result
  const changed = { ...options.changedByOthers };

  // Transactions by editor: `<editor>/<tab>` has that of `<editor>`.
  const txs = new Map<string, Plain<query.TxState>>();
  const editorOf = (docId: string) => docId.split('/')[0] ?? docId;
  const noTx = (): Plain<query.TxState> => ({
    active: false,
    dirty: false,
    ddl: false,
    started: null,
    broken: false,
  });
  const txOf = (docId: string) => txs.get(editorOf(docId)) ?? noTx();
  const begin = (docId: string, dirty: boolean) => {
    const tx = { ...txOf(docId), active: true, dirty: txOf(docId).dirty || dirty };
    txs.set(editorOf(docId), tx);
    return tx;
  };
  const end = (docId: string) => {
    txs.delete(editorOf(docId));
    return noTx();
  };

  const item = (name: string) => ({ name, system: false, inactive: false, detail: '' });
  const explorer = {
    groups: [
      { kind: 'table', title: 'Таблицы', items: [item('GOODS'), item('STOCK')] },
      { kind: 'procedure', title: 'Процедуры', items: [item('P_RECALC')] },
      {
        kind: 'package',
        title: 'Пакеты',
        items: [{ ...item('PK'), members: [{ kind: 'function', name: 'F_PRICE', private: true }] }],
      },
      { kind: 'view', title: 'Представления', items: [item('V_GOODS')] },
      { kind: 'generator', title: 'Генераторы', items: [item('G_ID')] },
      { kind: 'exception', title: 'Исключения', items: [item('E_STOP')] },
      { kind: 'index', title: 'Индексы', items: [item('IX_NAME')] },
    ],
  };
  const typeOf = (name: string, length: number, precision: number, scale: number) => ({
    name,
    length,
    precision,
    scale,
    subType: '',
    segment: 0,
    charset: '',
  });
  const column = (name: string, type: ReturnType<typeof typeOf>) => ({
    name,
    origName: name,
    domain: '',
    type,
    collation: '',
    notNull: name === 'ID',
    default: '',
    computed: '',
    description: '',
  });
  const table = (name: string) =>
    ({
      name,
      temporary: '',
      security: '',
      columns: [
        column('ID', typeOf('INTEGER', 0, 0, 0)),
        column('NAME', typeOf('VARCHAR', 80, 0, 0)),
        column('PRICE', typeOf('NUMERIC', 0, 15, 2)),
      ],
      primaryKey: { name: `PK_${name}`, columns: ['ID'] },
      uniques: [],
      foreignKeys: [],
      checks: [],
      indices: [],
      description: '',
    }) as unknown as Plain<ddl.Table>;

  const result = (docId: string, verb: string, rows: unknown[][], affected: number) => ({
    result: {
      columns:
        rows.length > 0
          ? [
              { name: 'ID', type: 'LONG' },
              { name: 'NAME', type: 'VARYING' },
              { name: 'PRICE', type: 'INT64' },
            ]
          : [],
      rows: rows.map((r) => [...r]),
      more: false,
      affected,
      elapsedMs: 3,
      verb,
      tx: begin(docId, verb !== 'SELECT'),
      committedDdl: false,
    },
  });

  const save = (docId: string, edits: Plain<api.RowEdit>[], commit: boolean) => {
    const none = { applied: 0, failed: 0, conflicts: [] as unknown[], tx: txOf(docId) };
    for (const [i, e] of edits.entries()) {
      const id = e.key[0]?.value ?? '';
      const now = changed[id];
      if (now !== undefined && e.was.some((w) => w.column === 'PRICE' && w.value !== now)) {
        return {
          ...none,
          failed: i,
          conflicts: [{ edit: i, now: [{ column: 'PRICE', value: now }] }],
        };
      }
    }
    if (commit && options.commitUnknown) {
      end(docId);
      const error = {
        message: 'Связь прервалась во время COMMIT',
        sqlCode: 0,
        gdsCode: 0,
        sqlState: '',
        offset: -1,
      };
      return { ...none, failed: edits.length, error, unknown: true, tx: noTx() };
    }
    for (const e of edits) {
      const row = goods.find((r) => r[0] === e.key[0]?.value);
      const price = e.values.find((v) => v.column === 'PRICE')?.value;
      if (row && price != null) row[2] = price;
    }
    return { ...none, applied: edits.length, tx: commit ? end(docId) : begin(docId, true) };
  };

  // Drafts outlive a reload of the page, as the file does a restart.
  const draftKey = (profileId: string) => `e2e:drafts:${profileId}`;
  const editor = { id: 'x', title: 'SQL', tabs: [{ title: 'Запрос 1', text: '' }], active: 0 };

  const connected = new Map<string, number>(); // connections made, by profile

  const backend: Record<string, (...args: never[]) => unknown> = {
    Version: () => 'v0.13.0',
    CountRows: () => ({ rows: 1234567 }),
    ObjectDDL: (_conn: string, _kind: string, name: string) =>
      `CREATE TABLE ${name} (ID INTEGER, PRICE DOM$PRICE)`,
    Settings: () => ({
      theme: 'light',
      scale: 0,
      codeFont: { family: '', size: 14, ligatures: false },
      gridFont: { family: '', size: 12 },
      dateFormat: 'dmy',
      decimalMark: 'comma',
      triggerView: 'text',
      endIdleTx: false,
      panels: {},
      favorites: [],
      snippets: [],
      ...(JSON.parse(sessionStorage.getItem('e2e:settings') ?? '{}') as object),
    }),
    SaveSettings: (settings: unknown) => {
      sessionStorage.setItem('e2e:settings', JSON.stringify(settings));
      return null;
    },
    Profiles: () => profiles,
    Connections: () => [],
    Connect: (id: string) => {
      const p = profiles.find((x) => x.id === id);
      if (!p) throw new Error(`no profile ${id}`);
      const n = (connected.get(id) ?? 0) + 1;
      connected.set(id, n);
      return {
        id: n === 1 ? `c-${id}` : `c-${id}-${String(n)}`,
        profileId: id,
        name: p.name,
        env: p.env,
        readOnly: false,
        server: {
          version: '5.0.3',
          ods: '13.1',
          charset: 'UTF8',
          cipher: id === 'dev' ? 'ChaCha64' : '',
        },
        txMode: 'READ COMMITTED, NO WAIT',
      };
    },
    Drafts: (profileId: string) => {
      const kept = sessionStorage.getItem(draftKey(profileId));
      return kept ? (JSON.parse(kept) as unknown) : (options.drafts ?? [editor]);
    },
    SaveDrafts: (profileId: string, drafts: unknown) => {
      sessionStorage.setItem(draftKey(profileId), JSON.stringify(drafts));
      return null;
    },
    Explorer: () => explorer,
    Complete: () => ({ from: 0, items: [], loading: false }),
    // Only a FROM gets a line of its own.
    FormatSQL: (text: string) => {
      const out = text.replace(/ from /g, '\nfrom ');
      return out === text ? [] : [{ start: 0, end: text.length, text: out }];
    },
    // The whole text is the statement.
    PlanRun: (text: string) => ({
      sql: text,
      start: 0,
      end: text.length,
      params: text.includes(':ID') ? ['ID'] : [],
      error: text.trim() ? '' : 'Нет оператора под курсором',
      endsTx: /^(commit|rollback)$/i.test(text) ? text.toLowerCase() : '',
    }),
    Execute: (_conn: string, docId: string, sql: string) => {
      const verb = sql.trim().split(/\s/)[0]?.toUpperCase() ?? '';
      if (sql.includes('changed')) {
        const [first = [], second = []] = goods;
        const rows = [[...first.slice(0, 2), '11.00'], second, ['4', 'Шплинт', '0.90']];
        return result(docId, verb, rows, -1);
      }
      if (verb === 'SELECT') {
        read = options.pageSize ?? goods.length;
        const res = result(docId, verb, goods.slice(0, read), -1);
        res.result.more = options.moreRows ?? read < goods.length;
        return res;
      }
      if (verb === 'COMMIT') {
        return { result: { ...result(docId, verb, [], -1).result, tx: end(docId) } };
      }
      if (verb === 'UPDATE') return result(docId, verb, [], goods.length);
      return {
        ...result(docId, 'SELECT', [], 0),
        error: {
          message: `Token unknown: ${verb}`,
          sqlCode: -104,
          gdsCode: 0,
          sqlState: '42000',
          offset: 0,
        },
      };
    },
    Fetch: (_conn: string, _docId: string, n: number) => {
      if (options.pageSize) {
        const rows = goods.slice(read, read + n);
        read += rows.length;
        return { rows, more: read < goods.length };
      }
      if (!options.moreRows) return { rows: [], more: false };
      return { rows: [['4', '00123', '12.05']], more: false };
    },
    Commit: (_conn: string, docId: string) => end(docId),
    Rollback: (_conn: string, docId: string) => end(docId),
    AbortDoc: (_conn: string, docId: string) => {
      end(docId);
      return null;
    },
    CloseDoc: (_conn: string, docId: string) => {
      if (!docId.includes('/')) end(docId);
      return null;
    },
    OpenTable: (_conn: string, name: string) => table(name),
    TableEditorInfo: () => ({
      major: 5,
      charset: 'UTF8',
      readOnly: false,
      types: [
        { name: 'INTEGER', length: false, precision: false, text: false, since: 3 },
        { name: 'NUMERIC', length: false, precision: true, text: false, since: 3 },
        { name: 'VARCHAR', length: true, precision: false, text: true, since: 3 },
      ],
      domains: [{ name: 'D_NAME', type: { ...typeOf('VARCHAR', 200, 0, 0) } }],
      charsets: [{ name: 'UTF8', collations: ['UTF8', 'UNICODE_CI'] }],
      tables: ['GOODS', 'STOCK'],
    }),
    RefreshMetadata: (connId: string) => {
      emit('meta:changed', connId);
      return null;
    },
    TableData: (_conn: string, name: string) => ({
      table: name,
      sql: `SELECT ID, NAME, PRICE FROM ${name}`,
      columns: [
        { field: 'ID', editable: true, key: true },
        { field: 'NAME', editable: !options.binaryNames, key: false, binary: options.binaryNames },
        { field: 'PRICE', editable: true, key: false },
      ],
      key: ['ID'],
      readOnly: '',
      lookups: [],
    }),
    SaveRows: (
      _conn: string,
      docId: string,
      _table: string,
      edits: Plain<api.RowEdit>[],
      commit: boolean,
    ) => save(docId, edits, commit),
    LogClient: () => null,
  };

  const calls: Call[] = [];
  const missing: string[] = [];
  const clipboard: string[] = [];
  const failures = { ...options.failures };
  const listeners = new Map<string, Set<(data: unknown) => void>>();
  const emit = (event: string, data?: unknown) => {
    listeners.get(event)?.forEach((f) => {
      f(data);
    });
  };
  const app = new Proxy(
    {},
    {
      get:
        (_, name: string) =>
        (...args: unknown[]) => {
          // As it was at the call: the page may change its objects later.
          calls.push({ name, args: JSON.parse(JSON.stringify(args)) as unknown[] });
          const left = failures[name] ?? 0;
          if (left > 0) {
            failures[name] = left - 1;
            // Wails rejects with the text of the error.
            // eslint-disable-next-line @typescript-eslint/prefer-promise-reject-errors
            return Promise.reject('Соединение с сервером потеряно');
          }
          const f = (backend[name] ?? window.e2eJobs?.[name]) as
            ((...a: unknown[]) => unknown) | undefined;
          if (!f) {
            missing.push(name);
            return Promise.reject(new Error(`the mock backend has no ${name}`));
          }
          const wait = options.delays?.[name];
          if (wait) {
            return new Promise((r) => setTimeout(r, wait)).then(() => f(...args));
          }
          return new Promise((resolve) => {
            resolve(f(...args));
          }).then((v) => structuredClone(v));
        },
    },
  );
  Object.assign(window, {
    go: { api: { App: app } },
    runtime: {
      ClipboardSetText: (text: string) => {
        clipboard.push(text);
        return Promise.resolve(true);
      },
      ClipboardGetText: () => Promise.resolve(clipboard.at(-1) ?? ''),
      EventsOnMultiple: (event: string, f: (data: unknown) => void) => {
        const set = listeners.get(event) ?? new Set();
        listeners.set(event, set.add(f));
        return () => set.delete(f);
      },
    },
    e2e: {
      calls,
      missing,
      clipboard,
      emit,
    } satisfies E2E,
  });
}
