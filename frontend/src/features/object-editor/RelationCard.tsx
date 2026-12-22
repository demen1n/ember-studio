import { useState } from 'react';

import { ResultGrid, type Row } from '../results/ResultGrid';
import { TriggersTab } from '../table-editor/TriggersTab';
import { fieldColumns } from './columns';
import { DdlView } from './DdlView';
import { DepsView } from './DepsView';
import { useRelationDetails } from './useRelationDetails';

type Tab = 'fields' | 'triggers' | 'deps' | 'ddl';

const tabTitles: Record<Tab, string> = {
  fields: 'Поля',
  triggers: 'Триггеры',
  deps: 'Зависимости',
  ddl: 'DDL',
};

const tabs: Tab[] = ['fields', 'triggers', 'deps', 'ddl'];

interface RelationCardProps {
  connId: string;
  name: string;
  onOpenObject: (kind: string, name: string) => void;
}

// The generated models are classes; the grid takes plain rows.
const rows = (list: object[]) => list as Row[];

// RelationCard shows a view; tables have their own editor.
export function RelationCard({ connId, name, onOpenObject }: RelationCardProps) {
  const [tab, setTab] = useState<Tab>('fields');

  const { details, error } = useRelationDetails(connId, 'view', name, tab);

  return (
    <div className="object-card">
      <div className="object-header">
        <strong>{name}</strong>
        {details?.description && <span className="muted"> — {details.description}</span>}
      </div>
      <div className="sub-tabs">
        {tabs.map((t) => (
          <button
            key={t}
            type="button"
            className={t === tab ? 'active' : ''}
            onClick={() => {
              setTab(t);
            }}
          >
            {tabTitles[t]}
          </button>
        ))}
      </div>
      <div className="object-body">
        {error && <div className="tree-error">{error}</div>}
        {details && tab === 'fields' && (
          <ResultGrid columns={fieldColumns} rows={rows(details.fields)} />
        )}
        {details && tab === 'triggers' && (
          <TriggersTab connId={connId} list={details.triggers} onOpen={onOpenObject} />
        )}
        {tab === 'deps' && (
          <DepsView connId={connId} kind="view" name={name} revision="" onOpen={onOpenObject} />
        )}
        {tab === 'ddl' && <DdlView connId={connId} kind="view" name={name} />}
      </div>
    </div>
  );
}
