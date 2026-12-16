import { useCallback, useState } from 'react';

import { Plan, PlanRun } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { clearMarkers, markError, selectionOffsets } from './markers';
import type { CodeEditor } from './SqlEditor';
import type { TxView } from './useSqlRunner';

export interface PlanView {
  sql: string;
  detailed: boolean;
  text: string;
  error?: api.SQLError;
  message: string;
  loading: boolean;
}

// usePlan asks the server for statement plans without executing them.
export function usePlan(connId: string, docId: string, setTx: (tx: TxView) => void) {
  const [view, setView] = useState<PlanView>();
  const [detailed, setDetailed] = useState(false);

  const load = useCallback(
    async (sql: string, det: boolean, editor?: CodeEditor, start = 0) => {
      setView({ sql, detailed: det, text: '', message: '', loading: true });
      try {
        const res = await Plan(connId, docId, sql, det);
        setTx(res.tx);
        setView({
          sql,
          detailed: det,
          text: res.plan,
          error: res.error,
          message:
            !res.error && !res.plan ? 'Оператор подготовлен без ошибок, плана у него нет' : '',
          loading: false,
        });
        if (res.error && editor && res.error.offset >= 0) {
          markError(editor, start + res.error.offset, res.error.message);
        }
      } catch (e) {
        setView({ sql, detailed: det, text: '', message: errorText(e), loading: false });
      }
    },
    [connId, docId, setTx],
  );

  // atCursor plans the statement under the cursor (or the selection).
  const atCursor = useCallback(
    async (editor: CodeEditor) => {
      const sel = selectionOffsets(editor);
      const plan = await PlanRun(sel.text, sel.cursor, sel.start, sel.end);
      if (plan.error) {
        setView({ sql: '', detailed, text: '', message: plan.error, loading: false });
        return;
      }
      clearMarkers(editor);
      await load(plan.sql, detailed, editor, plan.start);
    },
    [load, detailed],
  );

  return { view, detailed, setDetailed, load, atCursor };
}
