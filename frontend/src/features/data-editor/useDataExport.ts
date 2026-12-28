import { useCallback, useState } from 'react';

import { getSettings } from '../../app/settings';
import { errorText } from '../../shared/errors';
import { Cancel, CloseDoc, Export } from '../../wailsjs/go/api/App';
import { api } from '../../wailsjs/go/models';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import { exported, type ExportProgress, exporting } from '../sql-editor/exportText';

export type DataExport = ReturnType<typeof useDataExport>;

// useDataExport writes all the rows of a query to a file, in a transaction
// of its own: the rows on the screen are read on as before.
export function useDataExport(connId: string, docId: string, sql: string | undefined) {
  const [note, setNote] = useState({ text: '', failed: false });
  const [running, setRunning] = useState(false);

  const start = useCallback(
    async (format: 'csv' | 'xlsx') => {
      if (sql === undefined) return;
      setRunning(true);
      setNote({ text: exporting(0), failed: false });
      const off = EventsOn('export:progress', (p: ExportProgress) => {
        if (p.connId === connId && p.docId === docId)
          setNote({ text: exporting(p.rows), failed: false });
      });
      try {
        const { dateFormat, decimalMark } = getSettings();
        const opt = new api.ExportOptions({ format, dateFormat, decimalMark });
        const out = await Export(connId, docId, sql, {}, opt);
        setNote({ text: exported(out), failed: out.error !== '' });
      } catch (e) {
        setNote({ text: errorText(e), failed: true });
      } finally {
        off();
        CloseDoc(connId, docId, false).catch(() => undefined); // the rows are in the file
        setRunning(false);
      }
    },
    [connId, docId, sql],
  );
  const stop = useCallback(() => {
    Cancel(connId, docId).catch((e: unknown) => {
      setNote({ text: errorText(e), failed: true });
    });
  }, [connId, docId]);

  return { note, running, start, stop };
}
