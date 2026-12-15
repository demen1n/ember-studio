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
  sql: 'SQL',
  script: 'скрипт',
  import: 'импорт',
  search: 'поиск',
  compare: 'diff',
  monitor: 'MON$',
};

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
          <span className="doc-icon">{d.type === 'object' ? d.kind : icons[d.type]}</span>
          {docTitle(d)}
          {dirty(d.id) && (
            <span className="doc-dirty" title="Есть несохранённые или незакоммиченные изменения">
              {' '}
              ●
            </span>
          )}
          <button
            type="button"
            title="Закрыть"
            onClick={(e) => {
              e.stopPropagation();
              onClose(d.id);
            }}
          >
            ✕
          </button>
        </div>
      ))}
      <button type="button" className="doc-new" title="Новый SQL-редактор" onClick={onNewSql}>
        +
      </button>
      <button type="button" className="doc-new" title="Новый скрипт" onClick={onNewScript}>
        + скрипт
      </button>
      <button
        type="button"
        className="doc-new"
        title="Открыть скрипт из файла"
        onClick={onOpenScript}
      >
        открыть…
      </button>
    </div>
  );
}
