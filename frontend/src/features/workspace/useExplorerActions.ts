import { useLayoutEffect, useMemo, useRef, useState } from 'react';

import { DropDDL, ObjectDDL, ProcedureCall, SelectQuery } from '../../wailsjs/go/api/App';
import { ClipboardSetText } from '../../wailsjs/runtime/runtime';
import { errorText } from '../../shared/errors';
import { type DebugTarget, routineTarget } from '../debugger/target';
import type { ExplorerActions } from '../explorer/ExplorerTree';
import { computeStatistics, switchObject } from '../object-actions/actions';
import type { Ask } from '../object-actions/context';
import { templates } from './templates';
import type { OpenObject } from './goto';

interface Docs {
  openObject: OpenObject;
  openSql: (title: string, text: string, autorun?: boolean) => void;
  openImport: (table: string) => void;
  openDebug: (target: DebugTarget) => void;
}

// useExplorerActions turns explorer commands into tabs of the workspace. The
// actions stay the same while the tabs change, on every key in an editor: new
// ones would draw the whole tree again.
export function useExplorerActions(connId: string, current: Docs, ask: Ask) {
  const [error, setError] = useState('');

  const docs = useRef(current);
  useLayoutEffect(() => {
    docs.current = current;
  }, [current]);

  const actions = useMemo<Omit<ExplorerActions, 'refresh'>>(() => {
    const run = (p: Promise<unknown>) => {
      setError('');
      p.catch((e: unknown) => {
        setError(errorText(e));
      });
    };
    return {
      open: (...args) => {
        docs.current.openObject(...args);
      },
      create: (kind) => {
        const text = templates[kind];
        if (text) docs.current.openSql('SQL', text);
        else docs.current.openObject(kind, '');
      },
      openData: (_kind, name) => {
        run(
          SelectQuery(name).then((sql) => {
            docs.current.openSql(name, sql, true);
          }),
        );
      },
      importData: (_kind, name) => {
        docs.current.openImport(name);
      },
      // Without parameters to ask for there would be no way back: the call
      // waits for F9.
      runProcedure: (name) => {
        run(
          ProcedureCall(connId, name).then(({ sql, asks }) => {
            docs.current.openSql(name, sql, asks);
          }),
        );
      },
      debug: (kind, name, pack) => {
        docs.current.openDebug(routineTarget(kind, name, pack));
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
            docs.current.openSql(`CREATE ${name}`, sql);
          }),
        );
      },
      dropScript: (kind, name) => {
        run(
          DropDDL(connId, kind, name).then((sql) => {
            docs.current.openSql(`DROP ${name}`, sql);
          }),
        );
      },
      copyName: (name) => {
        run(ClipboardSetText(name));
      },
    };
  }, [connId, ask]);

  return {
    actions,
    error,
    clearError: () => {
      setError('');
    },
  };
}
