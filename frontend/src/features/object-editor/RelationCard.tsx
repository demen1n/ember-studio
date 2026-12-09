import { useEffect, useState } from 'react';

import { RelationDetails } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { ResultGrid, type Row } from '../results/ResultGrid';
import { fieldColumns, indexColumns, keyColumns, triggerColumns } from './columns';
import { DdlView } from './DdlView';

type Tab = 'fields' | 'keys' | 'indices' | 'triggers' | 'ddl';

const tabTitles: Record<Tab, string> = {
  fields: 'Поля',
  keys: 'Ключи',
  indices: 'Индексы',
  triggers: 'Триггеры',
  ddl: 'DDL',
};

interface RelationCardProps {
  connId: string;
  kind: string;
  name: string;
}

// The generated models are classes; the grid takes plain rows.
const rows = (list: object[]) => list as Row[];

export function RelationCard({ connId, kind, name }: RelationCardProps) {
  const [details, setDetails] = useState<api.RelationDetails>();
  const [error, setError] = useState('');
  const [tab, setTab] = useState<Tab>('fields');

  useEffect(() => {
    RelationDetails(connId, kind, name).then(setDetails, (e: unknown) => {
      setError(errorText(e));
    });
  }, [connId, kind, name]);

  const tabs: Tab[] =
    kind === 'table'
      ? ['fields', 'keys', 'indices', 'triggers', 'ddl']
      : ['fields', 'triggers', 'ddl'];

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
        {details && tab === 'keys' && <ResultGrid columns={keyColumns} rows={rows(details.keys)} />}
        {details && tab === 'indices' && (
          <ResultGrid columns={indexColumns} rows={rows(details.indices)} />
        )}
        {details && tab === 'triggers' && (
          <ResultGrid columns={triggerColumns} rows={rows(details.triggers)} />
        )}
        {tab === 'ddl' && <DdlView connId={connId} kind={kind} name={name} />}
      </div>
    </div>
  );
}
