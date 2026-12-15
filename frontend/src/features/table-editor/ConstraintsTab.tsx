import { useState } from 'react';

import type { api } from '../../wailsjs/go/models';
import { ChecksTable } from './ChecksTable';
import { ForeignKeysTable } from './ForeignKeysTable';
import { KeysTable } from './KeysTable';
import type { Table } from './model';

interface ConstraintsTabProps {
  info: api.TableEditorInfo;
  table: Table;
  details?: api.RelationDetails; // what the server has; none for a new table
  onChange: (t: Table) => void;
}

type Part = 'primary' | 'foreign' | 'checks' | 'uniques';

const parts: Part[] = ['primary', 'foreign', 'checks', 'uniques'];

const titles: Record<Part, string> = {
  primary: 'Первичный ключ',
  foreign: 'Внешние ключи',
  checks: 'Проверки',
  uniques: 'Уникальные',
};

const addTitles: Record<Part, string> = {
  primary: '+ первичный ключ',
  foreign: '+ внешний ключ',
  checks: '+ CHECK',
  uniques: '+ UNIQUE',
};

// withNew returns the table with an empty constraint added.
function withNew(t: Table, part: Part): Table {
  const key = { name: '', columns: [] };
  switch (part) {
    case 'primary':
      return { ...t, primaryKey: key };
    case 'foreign': {
      const fk = { ...key, refTable: '', refColumns: [], onUpdate: '', onDelete: '' };
      return { ...t, foreignKeys: [...(t.foreignKeys ?? []), fk] };
    }
    case 'checks':
      return { ...t, checks: [...(t.checks ?? []), { name: '', condition: '' }] };
    case 'uniques':
      return { ...t, uniques: [...(t.uniques ?? []), key] };
  }
}

// ConstraintsTab edits the constraints, each kind in a table of its own.
export function ConstraintsTab({ info, table, details, onChange }: ConstraintsTabProps) {
  const [part, setPart] = useState<Part>('primary');
  const columns = table.columns.map((c) => c.name);
  const primary = table.primaryKey ? [table.primaryKey] : [];
  const foreign = table.foreignKeys ?? [];
  const checks = table.checks ?? [];
  const uniques = table.uniques ?? [];
  const counts: Record<Part, number> = {
    primary: primary.length,
    foreign: foreign.length,
    checks: checks.length,
    uniques: uniques.length,
  };

  return (
    <div className="te-list">
      <div className="sub-tabs">
        {parts.map((p) => (
          <button
            key={p}
            type="button"
            className={p === part ? 'active' : ''}
            onClick={() => {
              setPart(p);
            }}
          >
            {titles[p]}
            {counts[p] > 0 && <span className="muted"> ({counts[p]})</span>}
          </button>
        ))}
      </div>
      <div className="te-actions">
        <button
          type="button"
          disabled={part === 'primary' && primary.length > 0}
          onClick={() => {
            onChange(withNew(table, part));
          }}
        >
          {addTitles[part]}
        </button>
      </div>
      <div className="te-scroll">
        {part === 'primary' && (
          <KeysTable
            kind="PRIMARY KEY"
            keys={primary}
            columns={columns}
            details={details}
            onChange={(keys) => {
              onChange({ ...table, primaryKey: keys[0] ?? null });
            }}
          />
        )}
        {part === 'foreign' && (
          <ForeignKeysTable
            keys={foreign}
            columns={columns}
            tables={info.tables}
            details={details}
            onChange={(foreignKeys) => {
              onChange({ ...table, foreignKeys });
            }}
          />
        )}
        {part === 'checks' && (
          <ChecksTable
            checks={checks}
            onChange={(list) => {
              onChange({ ...table, checks: list });
            }}
          />
        )}
        {part === 'uniques' && (
          <KeysTable
            kind="UNIQUE"
            keys={uniques}
            columns={columns}
            details={details}
            onChange={(keys) => {
              onChange({ ...table, uniques: keys });
            }}
          />
        )}
        {counts[part] === 0 && <div className="te-empty">нет</div>}
      </div>
    </div>
  );
}
