import type { api } from '../../wailsjs/go/models';
import { asEnv, envLabel } from './env';
import { Icon } from '../../shared/Icon';

interface ConnectionTabsProps {
  connections: api.Connection[];
  activeId?: string;
  onSelect: (id: string) => void;
  onClose: (id: string) => void;
}

export function ConnectionTabs({ connections, activeId, onSelect, onClose }: ConnectionTabsProps) {
  return (
    <div className="conn-tabs" role="tablist">
      {connections.map((c) => {
        const env = asEnv(c.env);
        return (
          <div
            key={c.id}
            role="tab"
            aria-selected={c.id === activeId}
            className={`conn-tab env-${env}${c.id === activeId ? ' active' : ''}`}
            onClick={() => {
              onSelect(c.id);
            }}
          >
            <span className={`env-badge env-${env}`}>{envLabel[env]}</span>
            {c.name}
            {c.readOnly && <span className="ro">RO</span>}
            <button
              type="button"
              title="Отключиться"
              onClick={(e) => {
                e.stopPropagation();
                onClose(c.id);
              }}
            >
              <Icon name="close" size={14} />
            </button>
          </div>
        );
      })}
    </div>
  );
}
