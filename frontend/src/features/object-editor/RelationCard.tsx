import { LoadError } from '../../shared/LoadError';
import { Tabs } from '../../shared/Tabs';
import { useState } from 'react';

import { ResultGrid, type Row } from '../results/ResultGrid';
import { TriggersTab } from '../table-editor/TriggersTab';
import { fieldColumns } from './columns';
import { DdlView } from './DdlView';
import { GrantsView } from './GrantsView';
import { DepsView } from './DepsView';
import { useRelationDetails } from './useRelationDetails';

type Tab = 'fields' | 'triggers' | 'deps' | 'grants' | 'ddl';

const tabTitles: Record<Tab, string> = {
  fields: 'Поля',
  triggers: 'Триггеры',
  deps: 'Зависимости',
  grants: 'Права',
  ddl: 'DDL',
};

const tabs: Tab[] = ['fields', 'triggers', 'deps', 'grants', 'ddl'];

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

  const { details, error, retry } = useRelationDetails(connId, 'view', name, tab);

  return (
    <div className="object-card">
      <div className="object-header">
        <strong>{name}</strong>
        {details?.description && <span className="muted"> — {details.description}</span>}
      </div>
      <Tabs
        label="Разделы представления"
        items={tabs.map((t) => ({ id: t, label: tabTitles[t] }))}
        active={tab}
        onChange={setTab}
      />
      <div className="object-body">
        {error && <LoadError error={error} onRetry={retry} />}
        {details && tab === 'fields' && (
          <ResultGrid columns={fieldColumns} rows={rows(details.fields)} />
        )}
        {details && tab === 'triggers' && (
          <TriggersTab connId={connId} list={details.triggers} onOpen={onOpenObject} />
        )}
        {tab === 'grants' && <GrantsView connId={connId} kind="view" name={name} />}
        {tab === 'deps' && (
          <DepsView connId={connId} kind="view" name={name} revision="" onOpen={onOpenObject} />
        )}
        {tab === 'ddl' && <DdlView connId={connId} kind="view" name={name} />}
      </div>
    </div>
  );
}
