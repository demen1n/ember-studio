import { useMemo, useState } from 'react';

import { DropDDL, ObjectDDL, ProcedureCall, SelectQuery } from '../../wailsjs/go/api/App';
import { ClipboardSetText } from '../../wailsjs/runtime/runtime';
import { errorText } from '../../shared/errors';
import type { ExplorerActions } from '../explorer/ExplorerTree';
import type { Goto } from './useDocs';

interface Docs {
  openObject: (kind: string, name: string, goto?: Goto) => void;
  openSql: (title: string, text: string, autorun?: boolean) => void;
  openImport: (table: string) => void;
}

// useExplorerActions turns explorer commands into tabs of the workspace.
export function useExplorerActions(connId: string, docs: Docs) {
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
        docs.openObject(kind, '');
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
  }, [connId, docs]);

  return {
    actions,
    error,
    clearError: () => {
      setError('');
    },
  };
}
