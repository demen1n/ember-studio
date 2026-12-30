import type { BackendOptions } from './backend';

// installJobs adds to the mock backend what runs for some time and reports,
// changes of tables and exports, the dialog about the program, and the procedure P_RECALC, the view V_GOODS and the cards of small objects. Like installBackend it runs in the page and uses nothing from outside.
export function installJobs(options: BackendOptions) {
  let runs = 0;
  const ran = (sql: string, day: string, profile: string) => ({
    entry: { sql, time: `${day}T00:00:00Z`, elapsedMs: 1, rows: 1 },
    profile,
  });
  let history = [
    ran('select 1 from old', '2026-01-01', 'Склад'),
    ran('select 2 from older', '2025-01-01', ''),
  ];
  const copies = [
    { name: 'ember-studio-20261228-080000.zip', time: '2026-12-28T08:00:00', size: 2048 },
  ];
  const plan = (steps: boolean) => ({
    plan: {
      statements: [
        { sql: 'ALTER TABLE GOODS ADD CONSTRAINT FK_GOODS', danger: '' },
        { sql: 'ALTER TABLE GOODS ALTER COLUMN NAME SET NOT NULL', danger: '' },
      ],
      blocked: [],
      warnings: [],
      steps,
    },
    script: 'ALTER TABLE GOODS ADD CONSTRAINT FK_GOODS;\n',
    changed: false,
    server: null,
  });
  let stop: (() => void) | undefined;
  const objectPlan = (sql: string) => ({
    plan: { statements: [{ sql, danger: '' }], blocked: [], warnings: [], steps: false },
    script: `${sql};\n`,
  });
  const routine = {
    kind: 'procedure',
    name: 'P_RECALC',
    parts: [{ title: 'Процедура', sql: 'CREATE OR ALTER PROCEDURE P_RECALC (ID INTEGER = 5)' }],
    readOnly: false,
    stamp: '1',
  };
  const pack = {
    kind: 'package',
    name: 'PK',
    parts: [
      { title: 'Заголовок', sql: 'CREATE OR ALTER PACKAGE PK\nAS\nBEGIN\nEND' },
      {
        title: 'Тело',
        sql: `RECREATE PACKAGE BODY PK\nAS\nBEGIN\n${'\n'.repeat(200)}FUNCTION F_PRICE RETURNS INTEGER AS BEGIN\n  RETURN 1;\nEND\nEND`,
      },
    ],
    readOnly: false,
    stamp: '1',
  };
  const view = {
    kind: 'view',
    name: 'V_GOODS',
    parts: [
      { title: 'Представление', sql: 'CREATE OR ALTER VIEW V_GOODS (\n  ID\n)\nAS\nselect ID' },
    ],
    readOnly: false,
    stamp: '1',
  };
  // The debugger: a procedure of three statements on lines 4 to 6.
  const program = {
    source:
      'CREATE OR ALTER PROCEDURE P_RECALC (ID INTEGER = 5)\nRETURNS (N INTEGER)\nAS BEGIN\n  N = ID;\n  N = N + 1;\n  SUSPEND;\nEND',
    lines: [4, 5, 6],
    outputs: ['N'],
    params: [
      { param: 'ID', name: 'ID', type: 'INTEGER', default: '5', hasValue: true, value: '5' },
    ],
  };
  let line = 0;
  let id = 0;
  let inside = false; // in a function of the package called on line 5
  const unit = {
    source:
      'RECREATE PACKAGE BODY PK AS BEGIN\nFUNCTION F RETURNS INTEGER AS BEGIN\n  RETURN 41;\nEND END',
    lines: [3],
  };
  const debugState = (from: number) => {
    const n = [null, id, id + 1, id + 1][line - 4];
    const done = line > 6;
    return {
      status: done ? 'finished' : 'paused',
      frames: [
        ...(inside
          ? [
              {
                name: 'PK.F',
                unit: 'PACKAGE BODY PK',
                at: { start: { line: 3, column: 3 }, end: { line: 3, column: 13 } },
                vars: [{ name: 'K', role: 'local', type: 'INTEGER', value: 77, changed: false }],
              },
            ]
          : []),
        {
          name: 'P_RECALC',
          unit: '',
          at: done ? null : { start: { line, column: 3 }, end: { line, column: 10 } },
          vars: [
            { name: 'ID', role: 'in', type: 'INTEGER', value: id, changed: false },
            { name: 'N', role: 'out', type: 'INTEGER', value: n, changed: from < 6 && from > 0 },
          ],
        },
      ],
      returned: null,
      note: '',
      rows: done ? [[n]] : [],
      suspended: done ? 1 : 0,
      error: '',
      handled: false,
      refusal: '',
      lasting: '',
      interrupted: false,
      late: false,
    };
  };
  window.e2eJobs = {
    HoldClose: () => null,
    Quit: () => null,
    Disconnect: () => null,
    Hover: () => '',
    DeleteProfile: () => null,
    TestConnection: () => ({ version: '5.0.3', ods: '13.1', charset: 'UTF8', cipher: 'ChaCha64' }),
    // The deleted connection is found among all only.
    History: (_profile: string, f: { text: string; all: boolean }, limit: number) => {
      const found = history.filter((h) => (f.all || h.profile) && h.entry.sql.includes(f.text));
      return { items: found.slice(0, limit), total: found.length };
    },
    Backups: () => ({ dir: 'C:\\copies', items: copies }),
    MakeBackup: () => {
      copies.unshift({ name: 'new.zip', time: '2026-12-29T09:30:00', size: 4096 });
      return null;
    },
    PickBackupDir: () => 'D:\\safe',
    RestoreBackup: () => null,
    RestoreNews: () => options.restored ?? { done: false, error: '' },
    ClearHistory: () => {
      history = [];
      return null;
    },
    // A pasted range without the ID that the table needs.
    ImportTarget: (_conn: string, name: string) => ({
      table: name,
      fields: ['ID', 'NAME'].map((f) => ({
        name: f,
        type: f === 'ID' ? 'INTEGER' : 'VARCHAR(80)',
        notNull: f === 'ID',
        generated: false,
        triggered: !!options.triggered,
        readOnly: false,
      })),
      key: ['ID'],
      generators: ['G_ID'],
    }),
    PasteImport: () => ({
      path: 'paste',
      label: 'буфер обмена',
      format: 'csv',
      encoding: 'UTF-8',
      delimiter: '\\t',
      quote: true,
      header: true,
      sheet: '',
      headerRow: 1,
    }),
    PreviewImport: () => ({
      columns: ['NAME'],
      rows: [['Шплинт']],
      encoding: 'UTF-8',
      sheets: [],
      problem: '',
      lines: [],
      bounds: [],
    }),
    AutoMapImport: () => [
      { field: 'ID', source: 'skip', column: 0, value: '', generator: '' },
      { field: 'NAME', source: 'column', column: 0, value: '', generator: '' },
    ],
    ImportSQL: () => 'INSERT INTO GOODS (NAME) VALUES (?)',
    StartImport: () => null,
    CancelImport: () => null,
    ForgetImport: () => null,
    PlanDebug: (text: string) => {
      const block = text.startsWith('execute block');
      return {
        sql: block ? text : '',
        start: 0,
        end: text.length,
        params: [],
        error: block ? '' : 'из редактора SQL отлаживается только EXECUTE BLOCK',
      };
    },
    DebugOpen: () => program,
    DebugStart: (_conn: string, _doc: string, _target: unknown, params: { ID: string }) => {
      line = 4;
      id = Number(params.ID);
      return { program, state: debugState(0) };
    },
    DebugRun: (
      _conn: string,
      _doc: string,
      cmd: { mode: string; breakpoints: { line: number }[] },
    ) => {
      const from = line;
      if (cmd.mode === 'into' || cmd.mode === 'out') {
        inside = cmd.mode === 'into';
        const state = debugState(0);
        if (inside) return state;
        const returned = {
          name: 'PK.F',
          role: 'local',
          type: 'INTEGER',
          value: 41,
          changed: false,
        };
        return { ...state, returned };
      }
      do line++;
      while (cmd.mode === 'continue' && line <= 6 && !cmd.breakpoints.some((b) => b.line === line));
      return debugState(from);
    },
    DebugUnit: () => unit,
    DebugEnd: () => null,
    Grants: () => ({
      rows: [
        {
          kind: 'role',
          grantee: 'R_READ',
          privileges: ['SELECT'],
          option: false,
          grantors: ['SYSDBA'],
        },
      ],
      script: 'GRANT SELECT ON GOODS TO ROLE R_READ;\n',
      allowed: ['SELECT', 'INSERT', 'UPDATE', 'DELETE', 'REFERENCES'],
    }),
    ObjectCard: (_conn: string, kind: string) => ({
      system: false,
      value: kind === 'generator' ? '41' : '',
      valueError: '',
      message: kind === 'exception' ? 'Стоп' : '',
      table: '',
      active: true,
      constraint: '',
      statistics: null,
    }),
    PlanObject: (...args: string[]) => objectPlan(args.slice(1).join(' ')),
    ExtractSchema: (_run: string, _conn: string, o: { grants: boolean; toFile: boolean }) => ({
      text: o.toFile ? '' : 'CREATE TABLE GOODS (ID INTEGER);\n',
      path: o.toFile ? '/tmp/structure.sql' : '',
      warnings: o.toFile ? ['сортировки не извлекаются'] : [],
    }),
    CompiledObjects: () => [
      { kind: 'procedure', name: 'P_RECALC', invalid: false, noBody: false },
      { kind: 'trigger', name: 'T_GOODS', invalid: true, noBody: false },
    ],
    RecompileScript: (_conn: string, objects: { name: string }[]) =>
      objects.map((o) => `CREATE OR ALTER ${o.name}`),
    RecompileObjects: (
      _run: string,
      _conn: string,
      objects: { kind: string; name: string }[],
      check: boolean,
    ) => ({
      outcomes: objects.map((o) => ({
        ...o,
        error: check && o.name === 'P_RECALC' ? 'Parameter mismatch' : '',
        skipped: false,
      })),
      stopped: '',
    }),
    CancelRecompile: () => undefined,
    PlanGrant: () => objectPlan('GRANT'),
    PlanRevoke: () => objectPlan('REVOKE'),
    OpenRoutine: (_conn: string, kind: string) =>
      kind === 'view' ? view : kind === 'package' ? pack : routine,
    Definition: (_conn: string, text: string) =>
      text.includes('PK.F_PRICE')
        ? { kind: 'package', name: 'PK', offset: 0, member: 'F_PRICE', memberKind: 'function' }
        : null,
    FindPackageRoutine: (parts: string[], _kind: string, name: string) => {
      const part = parts.findIndex((p) => p.includes(`FUNCTION ${name}`));
      const start = (parts[part]?.indexOf(`FUNCTION ${name}`) ?? 0) + 'FUNCTION '.length;
      return part < 0 ? null : { part, start, end: start + name.length };
    },
    NewRoutine: () => ({ ...view, name: '', stamp: '' }),
    ObjectNames: (_conn: string, text: string) => ({
      objects: [],
      domains: [...text.matchAll(/DOM\$\w+/g)].flatMap((m) => [m.index, m.index + m[0].length]),
    }),
    CheckRoutine: () => ({ changed: false, server: null }),
    ReplacedRoutine: (_conn: string, r: { name: string; parts: { sql: string }[] }) =>
      r.name !== 'V_GOODS' && r.parts[0]?.sql.includes('VIEW V_GOODS') ? view : null,
    HistoryPlan: () => ({ create: false, sql: 'INSERT' }),
    CompileRoutine: () => ({
      error: null,
      part: 0,
      routine: { ...view, stamp: '2' },
      history: { saved: 'database', reason: '' },
    }),
    ProcedureCall: () => ({
      sql: 'SELECT * FROM P_RECALC(\n  :ID -- INTEGER = 5\n)',
      asks: true,
    }),
    ParamHints: () => [
      { param: 'ID', name: 'ID', type: 'INTEGER', default: '5', hasValue: true, value: '5' },
    ],
    // It goes on until it is stopped.
    Export: (connId: string, docId: string) =>
      new Promise((resolve) => {
        const tx = { active: true, dirty: false, ddl: false, started: null, broken: false };
        stop = () => {
          resolve({ path: '', rows: 1500, shortened: 0, canceled: true, error: '', tx });
        };
        setTimeout(() => {
          window.e2e.emit('export:progress', { connId, docId, rows: 1500 });
        }, 50);
      }),
    RelationDetails: (_conn: string, kind: string, name: string) => ({
      kind,
      name,
      description: kind === 'view' ? 'Товары в наличии' : '',
      fields: kind === 'view' ? [{ position: 1, name: 'PRICE', type: 'NUMERIC(15, 2)' }] : [],
      keys: [],
      indices: [],
      triggers: [],
    }),
    Dependencies: () => ({
      uses: [],
      usedBy: [{ kind: 'procedure', name: 'P_RECALC', fields: ['ID', 'PRICE'], known: true }],
    }),
    About: () => ({
      version: 'v0.13.0',
      system: {
        os: 'Windows 11 (10.0.26100)',
        arch: 'amd64',
        go: 'go1.27',
        webView: '143.0.3650.96',
      },
    }),
    CheckUpdate: () => ({
      latest: options.latest ?? 'v0.13.0',
      newer: options.latest !== undefined,
      known: true,
    }),
    OpenPage: () => null,
    OpenLogs: () => null,
    PreviousCrash: () => options.crashedAt ?? '',
    // Only a FROM gets a line of its own.
    FormatSQL: (text: string) => {
      const out = text.replace(/ from /g, '\nfrom ');
      return out === text ? [] : [{ start: 0, end: text.length, text: out }];
    },
    CancelConnect: () => null,
    // The columns of GOODS after an alias, and nothing elsewhere.
    Complete: (_conn: string, text: string, offset: number) => {
      const word = /\.(\w*)$/.exec(text.slice(0, offset))?.[1];
      const items = ['ID', 'NAME', 'PRICE', 'PLACE'].map((label) => ({
        label,
        kind: 'field',
        detail: 'GOODS',
        insert: label,
        snippet: false,
      }));
      return word === undefined
        ? { from: 0, items: [], loading: false }
        : { from: offset - word.length, items, loading: false };
    },
    BlobImage: () => 'data:image/gif;base64,R0lGODlhAQABAAAAACH5BAEKAAEALAAAAAABAAEAAAICTAEAOw==',
    PickBlobFile: () => ({ token: 'f1', name: 'logo.png', size: 2048 }),
    Cancel: () => {
      stop?.();
      return null;
    },
    PlanTable: () => plan(options.failedAlter?.steps ?? false),
    PlanRestore: () => ({ plan: plan(false), lost: ['FK_GOODS'] }),
    RunScript: (_conn: string, runId: string) => {
      const failed = runs++ === 0 && options.failedAlter !== undefined;
      setTimeout(() => {
        window.e2e.emit('script:done', {
          runId,
          ok: failed ? 0 : 1,
          failed: 0,
          skipped: 0,
          rolledBack: 0,
          unknown: 0,
          canceled: false,
          error: failed ? 'NULLs present' : '',
          elapsedMs: 1,
        });
      }, 50);
      return { items: [], summary: {} };
    },
  };
}
