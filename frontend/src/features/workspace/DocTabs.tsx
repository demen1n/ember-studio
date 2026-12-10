import { docTitle, type Doc } from './useDocs';

interface DocTabsProps {
  docs: Doc[];
  activeId?: string;
  dirty: (id: string) => boolean;
  onSelect: (id: string) => void;
  onClose: (id: string) => void;
  onNewSql: () => void;
}

export function DocTabs({ docs, activeId, dirty, onSelect, onClose, onNewSql }: DocTabsProps) {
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
          <span className="doc-icon">{d.type === 'sql' ? 'SQL' : d.kind}</span>
          {docTitle(d)}
          {dirty(d.id) && (
            <span className="doc-dirty" title="Незакоммиченные изменения">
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
    </div>
  );
}
