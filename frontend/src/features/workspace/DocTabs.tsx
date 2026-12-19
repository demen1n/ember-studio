import { Icon, type IconName } from '../../shared/Icon';
import { kindIcon } from '../../shared/kindIcon';
import { docTitle, type Doc } from './useDocs';

interface DocTabsProps {
  docs: Doc[];
  activeId?: string;
  dirty: (id: string) => boolean;
  onSelect: (id: string) => void;
  onClose: (id: string) => void;
  onNewSql: () => void;
  onNewScript: () => void;
  onOpenScript: () => void;
}

const icons = {
  sql: 'sql',
  script: 'file',
  import: 'download',
  search: 'search',
  compare: 'compare',
  monitor: 'activity',
} as const;

function docIcon(d: Doc): IconName {
  if (d.type !== 'object') return icons[d.type];
  return kindIcon(d.kind) ?? 'table';
}

export function DocTabs(props: DocTabsProps) {
  const { docs, activeId, dirty, onSelect, onClose, onNewSql, onNewScript, onOpenScript } = props;
  return (
    <div className="doc-tabs" role="tablist">
      {docs.map((d) => (
        <div
          key={d.id}
          role="tab"
          aria-selected={d.id === activeId}
          className={`doc-tab${d.id === activeId ? ' active' : ''}`}
          onClick={() => {
            onSelect(d.id);
          }}
          onAuxClick={(e) => {
            if (e.button === 1) {
              onClose(d.id);
            }
          }}
          title={docTitle(d)}
        >
          <Icon name={docIcon(d)} />
          <span className="doc-title">{docTitle(d)}</span>
          {dirty(d.id) && (
            <span
              className="doc-dirty"
              title="Есть несохранённые или незакоммиченные изменения"
            ></span>
          )}
          <button
            type="button"
            title="Закрыть"
            onClick={(e) => {
              e.stopPropagation();
              onClose(d.id);
            }}
          >
            <Icon name="close" size={14} />
          </button>
        </div>
      ))}
      <button type="button" className="doc-new" title="Новый SQL-редактор" onClick={onNewSql}>
        <Icon name="plus" />
      </button>
      <button type="button" className="doc-new" title="Новый скрипт" onClick={onNewScript}>
        <Icon name="plus" />
        скрипт
      </button>
      <button
        type="button"
        className="doc-new"
        title="Открыть скрипт из файла"
        onClick={onOpenScript}
      >
        <Icon name="open" />
        открыть…
      </button>
    </div>
  );
}
