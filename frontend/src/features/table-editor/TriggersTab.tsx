import { useEffect, useState } from 'react';

import { RelationDetails } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { triggerColumns } from '../object-editor/columns';
import { ResultGrid, type Row } from '../results/ResultGrid';

interface TriggersTabProps {
  connId: string;
  table: string;
  revision: unknown; // changes when the table is re-read
  onOpen: (kind: string, name: string) => void;
}

// TriggersTab lists the triggers of the table; they open in the routine
// editor.
export function TriggersTab({ connId, table, revision, onOpen }: TriggersTabProps) {
  const [list, setList] = useState<api.TriggerRow[]>([]);
  const [error, setError] = useState('');
  useEffect(() => {
    RelationDetails(connId, 'table', table).then(
      (d) => {
        setList(d.triggers);
      },
      (e: unknown) => {
        setError(errorText(e));
      },
    );
  }, [connId, table, revision]);
  return (
    <div className="te-triggers">
      {error && <div className="tree-error">{error}</div>}
      <div className="te-line">
        {list.map((t) => (
          <button
            key={t.name}
            type="button"
            className="link"
            onClick={() => {
              onOpen('trigger', t.name);
            }}
          >
            {t.name}
          </button>
        ))}
        <button
          type="button"
          onClick={() => {
            onOpen('trigger', '');
          }}
        >
          + триггер
        </button>
      </div>
      <ResultGrid columns={triggerColumns} rows={list as object[] as Row[]} />
    </div>
  );
}
