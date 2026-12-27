import type { BackendOptions } from './backend';

// installTables adds the changes of tables to the mock backend. Like
// installBackend it runs in the page and uses nothing from outside.
export function installTables(options: BackendOptions) {
  let runs = 0;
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
  window.e2eTables = {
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
