import { useMemo, useState } from 'react';

import { DropDDL, ObjectDDL, ProcedureCall, SelectQuery } from '../../wailsjs/go/api/App';
import { ClipboardSetText } from '../../wailsjs/runtime/runtime';
import { errorText } from '../../shared/errors';
import { type DebugTarget, routineTarget } from '../debugger/target';
import type { ExplorerActions } from '../explorer/ExplorerTree';
import { computeStatistics, switchObject } from '../object-actions/actions';
import type { Ask } from '../object-actions/context';
import { templates } from './templates';
import type { Goto } from './useDocs';

interface Docs {
  openObject: (kind: string, name: string, goto?: Goto) => void;
  openSql: (title: string, text: string, autorun?: boolean) => void;
  openImport: (table: string) => void;
  openDebug: (target: DebugTarget) => void;
}

// useExplorerActions turns explorer commands into tabs of the workspace.
export function useExplorerActions(connId: string, docs: Docs, ask: Ask) {
  const [error, setError] = useState('');

  const actions = useMemo<Omit<ExplorerActions, 'refresh'>>(() => {
    const run = (p: Promise<unknown>) => {
      setError('');
      p.catch((e: unknown) => {
        setError(errorText(e));
      });
    };
    return {
      open: docs.openObject,
      create: (kind) => {
        const text = templates[kind];
        if (text) docs.openSql('SQL', text);
        else docs.openObject(kind, '');
      },
      openData: (_kind, name) => {
        run(
          SelectQuery(name).then((sql) => {
            docs.openSql(name, sql, true);
          }),
        );
      },
      importData: (_kind, name) => {
        docs.openImport(name);
      },
      // Without parameters to ask for there would be no way back: the call
      // waits for F9.
      runProcedure: (name) => {
        run(
          ProcedureCall(connId, name).then(({ sql, asks }) => {
            docs.openSql(name, sql, asks);
          }),
        );
      },
      debug: (kind, name, pack) => {
        docs.openDebug(routineTarget(kind, name, pack));
      },
      switchObject: (kind, name, on) => {
        ask(switchObject(connId, kind, name, on));
      },
      statistics: (kind, name) => {
        ask(computeStatistics(connId, kind, name));
      },
      createScript: (kind, name) => {
        run(
          ObjectDDL(connId, kind, name).then((sql) => {
            docs.openSql(`CREATE ${name}`, sql);
          }),
        );
      },
      dropScript: (kind, name) => {
        run(
          DropDDL(connId, kind, name).then((sql) => {
            docs.openSql(`DROP ${name}`, sql);
          }),
        );
      },
      copyName: (name) => {
        run(ClipboardSetText(name));
      },
    };
  }, [connId, docs, ask]);

  return {
    actions,
    error,
    clearError: () => {
      setError('');
    },
  };
}
