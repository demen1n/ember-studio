import { useEffect, useState } from 'react';

import { EmptyState } from '../../shared/EmptyState';
import { LoadError } from '../../shared/LoadError';
import { Tabs } from '../../shared/Tabs';
import { useLoaded } from '../../shared/useLoaded';
import { ObjectCard as ReadCard } from '../../wailsjs/go/api/App';
import { DdlView } from './DdlView';
import { DepsView } from './DepsView';
import { GrantsView } from './GrantsView';
import { kindTitles } from './kindTitles';
import { ExceptionHead, GeneratorHead, IndexHead } from './ObjectHead';

interface ObjectCardProps {
  connId: string;
  kind: string; // generator, exception, domain, role or index
  name: string;
  onOpenObject: (kind: string, name: string) => void;
  onDirty: (dirty: boolean) => void;
}

type Tab = 'ddl' | 'deps' | 'grants';

const tabs: [Tab, string, string[]][] = [
  ['ddl', 'DDL', ['generator', 'exception', 'domain', 'role', 'index']],
  ['deps', 'Зависимости', ['generator', 'exception', 'domain', 'index']],
  ['grants', 'Права', ['generator', 'exception', 'role']],
];

// ObjectCard shows an object without an editor of its own: what can be
// changed at once is above its DDL.
export function ObjectCard({ connId, kind, name, onOpenObject, onDirty }: ObjectCardProps) {
  const [tab, setTab] = useState<Tab>('ddl');
  const key = [connId, kind, name].join('\n');
  const {
    value: card,
    error,
    busy,
    retry,
  } = useLoaded(connId, key, () => ReadCard(connId, kind, name));
  const [edited, setEdited] = useState<string>(); // the text of an exception
  const dirty = edited !== undefined && card !== undefined && edited !== card.message;
  useEffect(() => {
    onDirty(dirty);
  }, [dirty, onDirty]);

  return (
    <div className="object-card">
      <div className="object-header">
        <strong>{name}</strong> <span className="muted">{kindTitles[kind] ?? kind}</span>
        {card?.table && (
          <>
            {' '}
            <button
              type="button"
              className="link"
              onClick={() => {
                onOpenObject('table', card.table);
              }}
            >
              {card.table}
            </button>
          </>
        )}
      </div>
      {error && <LoadError error={error} busy={busy} onRetry={retry} />}
      {!card && !error && <EmptyState />}
      {card && kind === 'generator' && (
        <GeneratorHead connId={connId} name={name} card={card} onRead={retry} />
      )}
      {card && kind === 'exception' && (
        <ExceptionHead
          connId={connId}
          name={name}
          card={card}
          draft={edited ?? card.message}
          onDraft={setEdited}
        />
      )}
      {card && kind === 'index' && <IndexHead connId={connId} name={name} card={card} />}
      <Tabs
        label="Разделы объекта"
        items={tabs
          .filter(([, , kinds]) => kinds.includes(kind))
          .map(([id, label]) => ({ id, label }))}
        active={tab}
        onChange={setTab}
      />
      <div className="object-body">
        {tab === 'ddl' && <DdlView connId={connId} kind={kind} name={name} />}
        {tab === 'deps' && (
          <DepsView connId={connId} kind={kind} name={name} revision="" onOpen={onOpenObject} />
        )}
        {tab === 'grants' && <GrantsView connId={connId} kind={kind} name={name} />}
      </div>
    </div>
  );
}
