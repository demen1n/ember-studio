import { useEffect, useState } from 'react';

import { RelationDetails } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { Icon } from '../../shared/Icon';

interface RelationChildrenProps {
  connId: string;
  revision: number;
  kind: string;
  name: string;
  onOpen: (kind: string, name: string) => void;
}

// RelationChildren lists fields, keys, indices and triggers of a table or view.
export function RelationChildren({ connId, revision, kind, name, onOpen }: RelationChildrenProps) {
  const [details, setDetails] = useState<api.RelationDetails>();
  const [error, setError] = useState('');

  useEffect(() => {
    RelationDetails(connId, kind, name).then(setDetails, (e: unknown) => {
      setError(errorText(e));
    });
  }, [connId, kind, name, revision]);

  if (error) return <div className="tree-error">{error}</div>;
  if (!details) return <div className="tree-leaf muted">Загрузка…</div>;

  return (
    <div className="tree-children">
      <SubGroup title="Поля" count={details.fields.length}>
        {details.fields.map((f) => (
          <div key={f.name} className="tree-leaf" title={f.description}>
            {f.name} <span className="muted">{f.domain || f.type}</span>
            {f.notNull && <span className="muted"> NOT NULL</span>}
          </div>
        ))}
      </SubGroup>
      {kind === 'table' && (
        <>
          <SubGroup title="Ключи" count={details.keys.length}>
            {details.keys.map((k) => (
              <div key={k.name} className="tree-leaf">
                {k.name} <span className="muted">{k.kind}</span>
              </div>
            ))}
          </SubGroup>
          <SubGroup title="Индексы" count={details.indices.length}>
            {details.indices.map((ix) => (
              <div
                key={ix.name}
                className={`tree-leaf${ix.active ? '' : ' inactive'}`}
                onDoubleClick={() => {
                  onOpen('index', ix.name);
                }}
              >
                {ix.name} <span className="muted">{ix.fields}</span>
              </div>
            ))}
          </SubGroup>
        </>
      )}
      <SubGroup title="Триггеры" count={details.triggers.length}>
        {details.triggers.map((t) => (
          <div
            key={t.name}
            className={`tree-leaf${t.active ? '' : ' inactive'}`}
            onDoubleClick={() => {
              onOpen('trigger', t.name);
            }}
          >
            {t.name} <span className="muted">{t.type.toLowerCase()}</span>
          </div>
        ))}
      </SubGroup>
    </div>
  );
}

function SubGroup({
  title,
  count,
  children,
}: {
  title: string;
  count: number;
  children: React.ReactNode;
}) {
  const [open, setOpen] = useState(false);
  return (
    <div>
      <div
        className="tree-node"
        onClick={() => {
          setOpen(!open);
        }}
      >
        <span className="twisty">
          {count > 0 && <Icon name={open ? 'down' : 'right'} size={14} />}
        </span>
        {title}
        <span className="tree-count">{count}</span>
      </div>
      {open && count > 0 && <div className="tree-children">{children}</div>}
    </div>
  );
}
